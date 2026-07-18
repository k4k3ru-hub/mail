//
// auth.go
//
package smtp

import (
    "fmt"
    stdSMTP "net/smtp"
)

// AuthMethod specifies the SMTP authentication mechanism.
type AuthMethod string

const (
    AuthMethodNone    AuthMethod = "none"
    AuthMethodPlain   AuthMethod = "plain"
    AuthMethodCRAMMD5 AuthMethod = "cram-md5"
)


//
// Check whether auth method is valid.
//
func (m AuthMethod) IsValid() bool {
    switch m {
    case AuthMethodNone, AuthMethodPlain, AuthMethodCRAMMD5:
        return true
    default:
        return false
    }
}


//
// Validate auth method.
//
func (m AuthMethod) Validate() error {
    if len(m) > 16 {
        return fmt.Errorf("invalid parameter: auth_method=too_long")
    }
    if !m.IsValid() {
        return fmt.Errorf("invalid parameter: auth_method=%q", m)
    }
    return nil
}


//
// Build SMTP auth.
//
func buildAuth(config Config) (stdSMTP.Auth, error) {
    // Validate auth method.
    if err := config.AuthMethod.Validate(); err != nil {
        return nil, fmt.Errorf("failed to build smtp auth: %w", err)
    }

    switch config.AuthMethod {
    case AuthMethodNone:
        return nil, nil
    case AuthMethodPlain:
        return stdSMTP.PlainAuth("", config.Username, config.Password, config.Host), nil
    case AuthMethodCRAMMD5:
        return stdSMTP.CRAMMD5Auth(config.Username, config.Password), nil
    default:
        return nil, fmt.Errorf("failed to build SMTP auth: unsupported: auth_method=%q", config.AuthMethod)
    }
}
