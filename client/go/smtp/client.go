//
// client.go
//
package smtp

import (
    "context"
    "crypto/tls"
    "errors"
    "fmt"
    "net"
    stdSMTP "net/smtp"
    "strconv"

    internalRFC5322 "github.com/k4k3ru-hub/mail/client/go/internal/rfc5322"
    internalTypes   "github.com/k4k3ru-hub/mail/client/go/internal/types"
)


type Client struct {
    config Config
}


//
// Create new SMTP client.
//
// Version:
//   - 2026-07-17: Added.
//
func NewClient(config Config) (*Client, error) {
    // Validate config.
    config = normalizeConfig(config)
    if err := validateConfig(config); err != nil {
        return nil, fmt.Errorf("failed to create new smtp client: %w", err)
    }

    return &Client{
        config: config,
    }, nil
}


//
// Send email.
//
func (c *Client) Send(ctx context.Context, message internalTypes.Message) error {
    // Guard.
    if c == nil {
        return fmt.Errorf("failed to send email: missing required parameter: client=null")
    }
    if ctx == nil {
        return fmt.Errorf("failed to send email: missing required parameter: context=null")
    }

    // Apply default sender.
    if message.From.Email == "" {
        message.From = c.config.From
    }

    // Build email message.
    messageBytes, err := internalRFC5322.Build(message)
    if err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }

    if c.config.SendTimeout > 0 {
        var cancel context.CancelFunc
        ctx, cancel = context.WithTimeout(ctx, c.config.SendTimeout)
        defer cancel()
    }

    conn, err := c.dial(ctx)
    if err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }

    stopCloseOnCancel := context.AfterFunc(ctx, func() {
        _ = conn.Close()
    })
    defer stopCloseOnCancel()
    defer conn.Close()

    if err := setConnectionDeadline(conn, ctx); err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }

    client, err := stdSMTP.NewClient(conn, c.config.Host)
    if err != nil {
        return c.contextualError(ctx, "failed to create smtp protocol client", err)
    }
    defer client.Close()

    if c.config.LocalName != "" {
        if err := client.Hello(c.config.LocalName); err != nil {
            return c.contextualError(ctx, "failed to send SMTP greeting", err)
        }
    }

    if c.config.Security == SecuritySTARTTLS {
        if supported, _ := client.Extension("STARTTLS"); !supported {
            return fmt.Errorf("failed to send email: failed to start smtp tls: not supported: security=%q", SecuritySTARTTLS)
        }
        if err := client.StartTLS(c.config.TLSConfig.Clone()); err != nil {
            return c.contextualError(ctx, "failed to start smtp tls", err)
        }
    }

    auth, err := buildAuth(c.config)
    if err != nil {
        return fmt.Errorf("failed to send email: %w", err)
    }
    if auth != nil {
        if err := client.Auth(auth); err != nil {
            return c.contextualError(ctx, "failed to authenticate with smtp server", err)
        }
    }

    if err := client.Mail(message.From.Email); err != nil {
        return c.contextualError(ctx, "failed to set SMTP envelope sender", err)
    }
    for _, recipient := range message.Recipients() {
        if err := client.Rcpt(recipient.Email); err != nil {
            return c.contextualError(ctx, fmt.Sprintf("failed to set smtp envelope recipient: recipient=%q", recipient), err)
        }
    }

    dataWriter, err := client.Data()
    if err != nil {
        return c.contextualError(ctx, "failed to open smtp data writer", err)
    }
    if _, err := dataWriter.Write(messageBytes); err != nil {
        _ = dataWriter.Close()
        return c.contextualError(ctx, "failed to write smtp message data", err)
    }
    if err := dataWriter.Close(); err != nil {
        return c.contextualError(ctx, "failed to close smtp data writer", err)
    }

    if err := client.Quit(); err != nil {
        return c.contextualError(ctx, "failed to quit smtp session", err)
    }

    return nil
}


//
// Dial.
//
// Version:
//   - 2026-07-18: Added.
//
func (c *Client) dial(ctx context.Context) (net.Conn, error) {
    address := net.JoinHostPort(c.config.Host, strconv.Itoa(c.config.Port))
    dialer := &net.Dialer{
        Timeout: c.config.ConnectTimeout,
    }

    conn, err := dialer.DialContext(ctx, "tcp", address)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to smtp server: %w", err)
    }

    if c.config.Security != SecurityTLS {
        return conn, nil
    }

    if err := setConnectionDeadline(conn, ctx); err != nil {
        _ = conn.Close()
        return nil, fmt.Errorf("failed to connect to smtp server: %w", err)
    }

    tlsConn := tls.Client(conn, c.config.TLSConfig.Clone())
    if err := tlsConn.HandshakeContext(ctx); err != nil {
        _ = conn.Close()
        return nil, fmt.Errorf("failed to connect to smtp server: %w", err)
    }

    return tlsConn, nil
}


//
// Set connection deadline.
//
// Version:
//   - 2026-07-18: Added.
//
func setConnectionDeadline(conn net.Conn, ctx context.Context) error {
    deadline, ok := ctx.Deadline()
    if !ok {
        return nil
    }

    if err := conn.SetDeadline(deadline); err != nil {
        return fmt.Errorf("failed to set smtp deadline: %w", err)
    }

    return nil
}


func (c *Client) contextualError(ctx context.Context, operation string, err error) error {
    if contextErr := ctx.Err(); contextErr != nil {
        return fmt.Errorf("failed to send email: %s: %w", operation, contextErr)
    }
    if errors.Is(err, net.ErrClosed) {
        if contextErr := ctx.Err(); contextErr != nil {
            return fmt.Errorf("failed to send email: %s: %w", operation, contextErr)
        }
    }
    return fmt.Errorf("failed to send email: %s: %w", operation, err)
} 
