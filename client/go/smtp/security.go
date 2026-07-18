//
// security.go
//
package smtp

import (
    "fmt"
)

type Security string

const (
    // SecurityNone uses an unencrypted SMTP connection.
    // This should generally be limited to local development environments.
    SecurityNone Security = "none"

    // SecuritySTARTTLS connects using plain SMTP and upgrades the connection
    // with STARTTLS before authentication and message delivery.
    SecuritySTARTTLS Security = "starttls"

    // SecurityTLS establishes TLS immediately when connecting to the server.
    // This is commonly used with port 465.
    SecurityTLS Security = "tls"
)


//
// Check whether security is valid.
//
func (s Security) IsValid() bool {
    switch s {
    case SecurityNone, SecuritySTARTTLS, SecurityTLS:
        return true
    default:
        return false
    }
}


//
// Validate security.
//
func (s Security) Validate() error {
    if len(s) > 16 {
        return fmt.Errorf("invalid parameter: security=too_long")
    }
    if !s.IsValid() {
        return fmt.Errorf("invalid parameter: security=%q", s)
    }
    return nil
}
