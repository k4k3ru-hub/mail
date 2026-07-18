//
// address.go
//
package types

import (
    "fmt"
    "net/mail"
    "strings"
)


const (
    maxAddressNameLength  = 256
    maxEmailAddressLength = 254
)

// Address represents an email address and its optional display name.
type Address struct {
    Name  string
    Email string
}


//
// Validate address.
//
// Version:
//   - 2026-07-18: Added.
//
func (a Address) Validate() error {
    if len(a.Name) > maxAddressNameLength {
        return fmt.Errorf("invalid parameter: name=too_long")
    }
    if containsLineBreak(a.Name) {
        return fmt.Errorf("invalid parameter: name=contains_line_break")
    }
    if a.Email == "" {
        return fmt.Errorf("missing required parameter: email_address=empty")
    }
    if len(a.Email) > maxEmailAddressLength {
        return fmt.Errorf("invalid parameter: email_address=too_long")
    }
    if containsLineBreak(a.Email) {
        return fmt.Errorf("invalid parameter: email_address=contains_line_break")
    }

    parsedAddress, err := mail.ParseAddress(a.Email)
    if err != nil || parsedAddress.Name != "" || parsedAddress.Address != a.Email {
        return fmt.Errorf("invalid parameter: email_address=%q", a.Email)
    }

    return nil
}

//
// Check whether value contains a line break.
//
// Version:
//   - 2026-07-18: Added.
//
func containsLineBreak(value string) bool {
    return strings.ContainsAny(value, "\r\n")
}
