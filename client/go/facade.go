//
// facade.go
//
package mailclient

import (
    internalTypes "github.com/k4k3ru-hub/mail/client/go/internal/types"
    smtp          "github.com/k4k3ru-hub/mail/client/go/smtp"
)


//
// Public message types.
//
type Address = internalTypes.Address
type Attachment = internalTypes.Attachment
type Message = internalTypes.Message

//
// Public SMTP types.
//
type SMTPClient = smtp.Client
type SMTPConfig = smtp.Config
type SMTPAuthMethod = smtp.AuthMethod
type SMTPSecurity = smtp.Security

//
// SMTP authentication methods.
//
const (
    SMTPAuthMethodNone    = smtp.AuthMethodNone
    SMTPAuthMethodPlain   = smtp.AuthMethodPlain
    SMTPAuthMethodCRAMMD5 = smtp.AuthMethodCRAMMD5
)

//
// SMTP security modes.
//
const (
    SMTPSecurityNone     = smtp.SecurityNone
    SMTPSecuritySTARTTLS = smtp.SecuritySTARTTLS
    SMTPSecurityTLS      = smtp.SecurityTLS
)

//
// Create new SMTP client.
//
// Version:
//   - 2026-07-18: Added.
//
func NewSMTPClient(config SMTPConfig) (*SMTPClient, error) {
    return smtp.NewClient(config)
}
