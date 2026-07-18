//
// header.go
//
package rfc5322

import (
    "bytes"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    stdmime "mime"
    "net/mail"
    "sort"
    "strings"
    "time"

    internalTypes "github.com/k4k3ru-hub/mail/client/go/internal/types"
)

const (
    maxHeaderNameLength  = 64
    maxHeaderValueLength = 998
)

var reservedHeaderNames = map[string]struct{}{
    "bcc":                       {},
    "cc":                        {},
    "content-transfer-encoding": {},
    "content-type":              {},
    "date":                      {},
    "from":                      {},
    "message-id":                {},
    "mime-version":              {},
    "reply-to":                  {},
    "subject":                   {},
    "to":                        {},
}

//
// Write RFC 5322 headers.
//
// Version:
//   - 2026-07-18: Added.
//
func writeHeaders(buffer *bytes.Buffer, message internalTypes.Message, content *mimeContent) error {
    // Guard.
    if buffer == nil {
        return fmt.Errorf("failed to write RFC 5322 headers: missing required parameter: buffer=null")
    }
    if content == nil {
        return fmt.Errorf("failed to write RFC 5322 headers: missing required parameter: mime_content=null")
    }

    if err := validateCustomHeaders(message.Headers); err != nil {
        return fmt.Errorf("failed to write RFC 5322 headers: %w", err)
    }

    messageID, err := generateMessageID(message.From.Email)
    if err != nil {
        return fmt.Errorf("failed to write RFC 5322 headers: %w", err)
    }

    writeHeader(buffer, "Date", time.Now().Format(time.RFC1123Z))
    writeHeader(buffer, "Message-ID", messageID)
    writeHeader(buffer, "From", formatAddress(message.From))

    if len(message.To) > 0 {
        writeHeader( buffer, "To", formatAddresses(message.To))
    }
    if len(message.Cc) > 0 {
        writeHeader(buffer, "Cc", formatAddresses(message.Cc))
    }
    if message.ReplyTo != nil {
        writeHeader(buffer, "Reply-To", formatAddress(*message.ReplyTo))
    }

    writeHeader(buffer, "Subject", encodeHeaderText(message.Subject))
    writeHeader(buffer, "MIME-Version", "1.0")
    writeHeader(buffer, "Content-Type", content.contentType)

    if content.transferEncoding != "" {
        writeHeader(buffer, "Content-Transfer-Encoding", content.transferEncoding)
    }

    headerNames := make([]string, 0, len(message.Headers))

    for name := range message.Headers {
        headerNames = append(headerNames, name)
    }

    sort.Strings(headerNames)

    for _, name := range headerNames {
        writeHeader(buffer, name, message.Headers[name])
    }

    buffer.WriteString("\r\n")

    return nil
}

//
// Write a header field.
//
// Version:
//   - 2026-07-18: Added.
//
func writeHeader(buffer *bytes.Buffer, name string, value string) {
    buffer.WriteString(name)
    buffer.WriteString(": ")
    buffer.WriteString(value)
    buffer.WriteString("\r\n")
}

//
// Format an address.
//
// Version:
//   - 2026-07-18: Added.
//
func formatAddress(address internalTypes.Address) string {
    return (&mail.Address{
        Name:    address.Name,
        Address: address.Email,
    }).String()
}

//
// Format addresses.
//
// Version:
//   - 2026-07-18: Added.
//
func formatAddresses(addresses []internalTypes.Address) string {
    values := make([]string, 0, len(addresses))

    for _, address := range addresses {
        values = append(values, formatAddress(address))
    }

    return strings.Join(values, ", ")
}

//
// Encode a header text value.
//
// Version:
//   - 2026-07-18: Added.
//
func encodeHeaderText(value string) string {
    if value == "" || isASCII(value) {
        return value
    }

    return stdmime.QEncoding.Encode("UTF-8", value)
}

//
// Generate a Message-ID.
//
// Version:
//   - 2026-07-18: Added.
//
func generateMessageID(fromEmail string) (string, error) {
    randomBytes := make([]byte, 16)

    if _, err := rand.Read(randomBytes); err != nil {
        return "", fmt.Errorf("failed to generate message ID: %w", err)
    }

    domain := "localhost"

    atIndex := strings.LastIndexByte(fromEmail, '@')

    if atIndex >= 0 && atIndex+1 < len(fromEmail) {
        domain = fromEmail[atIndex+1:]
    }

    return "<" + hex.EncodeToString(randomBytes) + "@" + domain + ">", nil
}

//
// Validate custom headers.
//
// Version:
//   - 2026-07-18: Added.
//
func validateCustomHeaders(headers map[string]string) error {
    for name, value := range headers {
        if name == "" {
            return fmt.Errorf("invalid parameter: header_name=empty")
        }
        if len(name) > maxHeaderNameLength {
            return fmt.Errorf("invalid parameter: header_name=too_long")
        }
        if !isValidHeaderName(name) {
            return fmt.Errorf("invalid parameter: header_name=%q", name)
        }

        if _, exists := reservedHeaderNames[strings.ToLower(name)]; exists {
            return fmt.Errorf("invalid parameter: header_name=%q reason=reserved", name)
        }

        if len(value) > maxHeaderValueLength {
            return fmt.Errorf("invalid parameter: header_value=too_long header_name=%q", name)
        }
        if strings.ContainsAny(value, "\r\n") {
            return fmt.Errorf("invalid parameter: header_value=contains_line_break header_name=%q", name)
        }
    }

    return nil
}

//
// Check whether a header name is valid.
//
// Version:
//   - 2026-07-18: Added.
//
func isValidHeaderName(name string) bool {
    for index := 0; index < len(name); index++ {
        character := name[index]

        if character < 33 || character > 126 || character == ':' {
            return false
        }
    }

    return true
}

//
// Check whether a string contains ASCII characters only.
//
// Version:
//   - 2026-07-18: Added.
//
func isASCII(value string) bool {
    for index := 0; index < len(value); index++ {
        if value[index] >= 0x80 {
            return false
        }
    }

    return true
}
