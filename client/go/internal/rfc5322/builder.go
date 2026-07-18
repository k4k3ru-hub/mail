//
// builder.go
//
package rfc5322

import (
    "bytes"
    "fmt"

    internalTypes "github.com/k4k3ru-hub/mail/client/go/internal/types"
)

//
// Build an RFC 5322 email message.
//
// Version:
//   - 2026-07-18: Added.
//
func Build(message internalTypes.Message) ([]byte, error) {
    if err := message.Validate(); err != nil {
        return nil, fmt.Errorf("failed to build RFC 5322 message: %w", err)
    }

    content, err := buildMIMEContent(message)
    if err != nil {
        return nil, fmt.Errorf("failed to build RFC 5322 message: %w", err)
    }

    var buffer bytes.Buffer

    if err := writeHeaders(&buffer, message, content); err != nil {
        return nil, fmt.Errorf("failed to build RFC 5322 message: %w", err)
    }

    buffer.Write(content.body)

    return buffer.Bytes(), nil
}
