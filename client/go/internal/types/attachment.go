//
// attachment.go
//
package types

import (
    "fmt"
    stdmime "mime"
    "strings"
)

const (
    maxAttachmentFileNameLength    = 255
    maxAttachmentContentTypeLength = 255
)

// Attachment represents a file attached to an email message.
type Attachment struct {
    FileName    string
    ContentType string
    Data        []byte
}

//
// Validate attachment.
//
// Version:
//   - 2026-07-18: Added.
//
func (a Attachment) Validate() error {
    if a.FileName == "" {
        return fmt.Errorf("missing required parameter: file_name=empty")
    }
    if len(a.FileName) > maxAttachmentFileNameLength {
        return fmt.Errorf("invalid parameter: file_name=too_long")
    }
    if containsLineBreak(a.FileName) {
        return fmt.Errorf("invalid parameter: file_name=contains_line_break")
    }
    if strings.ContainsRune(a.FileName, '\x00') {
        return fmt.Errorf("invalid parameter: file_name=contains_null_byte")
    }

    if a.ContentType == "" {
        return fmt.Errorf("missing required parameter: content_type=empty")
    }
    if len(a.ContentType) > maxAttachmentContentTypeLength {
        return fmt.Errorf("invalid parameter: content_type=too_long")
    }
    if containsLineBreak(a.ContentType) {
        return fmt.Errorf("invalid parameter: content_type=contains_line_break")
    }

    mediaType, params, err := stdmime.ParseMediaType(a.ContentType)
    if err != nil || mediaType == "" || len(params) > 0 {
        return fmt.Errorf("invalid parameter: content_type=%q", a.ContentType)
    }

    if a.Data == nil {
        return fmt.Errorf("missing required parameter: data=null")
    }

    return nil
}
