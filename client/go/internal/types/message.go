//
// message.go
//
package types

import "fmt"

const (
    maxSubjectLength = 998
)

// Message represents a provider-independent email message.
type Message struct {
    From        Address
    To          []Address
    Cc          []Address
    Bcc         []Address
    ReplyTo     *Address
    Subject     string
    TextBody    string
    HTMLBody    string
    Headers     map[string]string
    Attachments []Attachment
}

//
// Validate message.
//
// Version:
//   - 2026-07-18: Added.
//
func (m Message) Validate() error {
    if err := m.From.Validate(); err != nil {
        return err
    }

    if len(m.To) == 0 && len(m.Cc) == 0 && len(m.Bcc) == 0 {
        return fmt.Errorf("missing required parameter: recipients=empty")
    }

    if err := validateAddresses("to", m.To); err != nil {
        return err
    }
    if err := validateAddresses("cc", m.Cc); err != nil {
        return err
    }
    if err := validateAddresses("bcc", m.Bcc); err != nil {
        return err
    }

    if m.ReplyTo != nil {
        if err := m.ReplyTo.Validate(); err != nil {
            return err
        }
    }

    if len(m.Subject) > maxSubjectLength {
        return fmt.Errorf("invalid parameter: subject=too_long")
    }
    if containsLineBreak(m.Subject) {
        return fmt.Errorf("failed to validate message: invalid parameter: subject=contains_line_break")
    }

    if m.TextBody == "" && m.HTMLBody == "" {
        return fmt.Errorf("missing required parameter: message_body=empty")
    }

    for _, attachment := range m.Attachments {
        if err := attachment.Validate(); err != nil {
            return err
        }
    }

    return nil
}

//
// Return all envelope recipients.
//
// Version:
//   - 2026-07-18: Added.
//
func (m Message) Recipients() []Address {
    recipients := make(
        []Address,
        0,
        len(m.To)+len(m.Cc)+len(m.Bcc),
    )

    recipients = append(recipients, m.To...)
    recipients = append(recipients, m.Cc...)
    recipients = append(recipients, m.Bcc...)

    return recipients
}

//
// Check whether message has a text body.
//
// Version:
//   - 2026-07-18: Added.
//
func (m Message) HasTextBody() bool {
    return m.TextBody != ""
}

//
// Check whether message has an HTML body.
//
// Version:
//   - 2026-07-18: Added.
//
func (m Message) HasHTMLBody() bool {
    return m.HTMLBody != ""
}

//
// Check whether message has attachments.
//
// Version:
//   - 2026-07-18: Added.
//
func (m Message) HasAttachments() bool {
    return len(m.Attachments) > 0
}

//
// Validate addresses.
//
// Version:
//   - 2026-07-18: Added.
//
func validateAddresses(fieldName string, addresses []Address) error {
    for index, address := range addresses {
        if err := address.Validate(); err != nil {
            return fmt.Errorf("%w: %s[%d]", err, fieldName, index)
        }
    }

    return nil
}
