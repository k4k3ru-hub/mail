//
// mime.go
//
package rfc5322

import (
    "bytes"
    "encoding/base64"
    "fmt"
    "io"
    stdmime "mime"
    "mime/multipart"
    "mime/quotedprintable"
    "net/textproto"
    "strings"

    internalTypes "github.com/k4k3ru-hub/mail/client/go/internal/types"
)

const (
    charsetUTF8 = "UTF-8"

    transferEncodingBase64 = "base64"

    transferEncodingQuoted = "quoted-printable"

    base64LineLength = 76
)

type mimeContent struct {
    contentType      string
    transferEncoding string
    body             []byte
}

//
// Build MIME content.
//
// Version:
//   - 2026-07-18: Added.
//
func buildMIMEContent(message internalTypes.Message) (*mimeContent, error) {
    if message.HasAttachments() {
        return buildMixedContent(message)
    }

    if message.HasTextBody() && message.HasHTMLBody() {
        return buildAlternativeContent(message.TextBody, message.HTMLBody)
    }

    if message.HasHTMLBody() {
        return buildSingleTextContent("text/html", message.HTMLBody)
    }

    return buildSingleTextContent("text/plain", message.TextBody)
}

//
// Build a single text MIME content.
//
// Version:
//   - 2026-07-18: Added.
//
func buildSingleTextContent(mediaType string, body string) (*mimeContent, error) {
    encodedBody, err := encodeQuotedPrintable(body)
    if err != nil {
        return nil, fmt.Errorf("failed to build single MIME content: %w", err)
    }

    contentType := stdmime.FormatMediaType(
        mediaType,
        map[string]string{
            "charset": charsetUTF8,
        },
    )

    if contentType == "" {
        return nil, fmt.Errorf("failed to build single MIME content: invalid parameter: media_type=%q", mediaType)
    }

    return &mimeContent{
        contentType:      contentType,
        transferEncoding: transferEncodingQuoted,
        body:             encodedBody,
    }, nil
}

//
// Build multipart/alternative MIME content.
//
// Version:
//   - 2026-07-18: Added.
//
func buildAlternativeContent(textBody string, htmlBody string) (*mimeContent, error) {
    var buffer bytes.Buffer

    multipartWriter := multipart.NewWriter(&buffer)

    if err := writeTextPart(multipartWriter, "text/plain", textBody); err != nil {
        return nil, fmt.Errorf("failed to build alternative MIME content: %w", err)
    }

    if err := writeTextPart(multipartWriter, "text/html", htmlBody); err != nil {
        return nil, fmt.Errorf("failed to build alternative MIME content: %w", err)
    }

    if err := multipartWriter.Close(); err != nil {
        return nil, fmt.Errorf("failed to build alternative MIME content: %w", err)
    }

    contentType := stdmime.FormatMediaType(
        "multipart/alternative",
        map[string]string{
            "boundary": multipartWriter.Boundary(),
        },
    )

    if contentType == "" {
        return nil, fmt.Errorf("failed to build alternative MIME content: invalid state: content_type=empty")
    }

    return &mimeContent{
        contentType: contentType,
        body:        buffer.Bytes(),
    }, nil
}

//
// Build multipart/mixed MIME content.
//
// Version:
//   - 2026-07-18: Added.
//
func buildMixedContent(message internalTypes.Message) (*mimeContent, error) {
    var buffer bytes.Buffer

    multipartWriter := multipart.NewWriter(&buffer)

    if message.HasTextBody() && message.HasHTMLBody() {
        alternativeContent, err := buildAlternativeContent(message.TextBody, message.HTMLBody)
        if err != nil {
            return nil, fmt.Errorf("failed to build mixed MIME content: %w", err)
        }

        header := make(textproto.MIMEHeader)
        header.Set("Content-Type", alternativeContent.contentType)

        partWriter, err := multipartWriter.CreatePart(header)
        if err != nil {
            return nil, fmt.Errorf("failed to build mixed MIME content: %w", err)
        }

        if _, err := partWriter.Write(alternativeContent.body); err != nil {
            return nil, fmt.Errorf("failed to build mixed MIME content: %w", err)
        }
    } else if message.HasHTMLBody() {
        if err := writeTextPart(multipartWriter, "text/html", message.HTMLBody); err != nil {
            return nil, fmt.Errorf("failed to build mixed MIME content: %w", err)
        }
    } else {
        if err := writeTextPart(multipartWriter, "text/plain", message.TextBody); err != nil {
            return nil, fmt.Errorf("failed to build mixed MIME content: %w", err)
        }
    }

    for index, attachment := range message.Attachments {
        if err := writeAttachmentPart(multipartWriter, attachment); err != nil {
            return nil, fmt.Errorf("failed to build mixed MIME content: attachment[%d]: %w", index, err)
        }
    }

    if err := multipartWriter.Close(); err != nil {
        return nil, fmt.Errorf("failed to build mixed MIME content: %w", err)
    }

    contentType := stdmime.FormatMediaType(
        "multipart/mixed",
        map[string]string{
            "boundary": multipartWriter.Boundary(),
        },
    )

    if contentType == "" {
        return nil, fmt.Errorf("failed to build mixed MIME content: invalid state: content_type=empty")
    }

    return &mimeContent{
        contentType: contentType,
        body:        buffer.Bytes(),
    }, nil
}

//
// Write a text MIME part.
//
// Version:
//   - 2026-07-18: Added.
//
func writeTextPart(multipartWriter *multipart.Writer, mediaType string, body string) error {
    if multipartWriter == nil {
        return fmt.Errorf("failed to write text MIME part: missing required parameter: multipart_writer=null")
    }

    contentType := stdmime.FormatMediaType(
        mediaType,
        map[string]string{
            "charset": charsetUTF8,
        },
    )

    if contentType == "" {
        return fmt.Errorf("failed to write text MIME part: invalid parameter: media_type=%q", mediaType)
    }

    header := make(textproto.MIMEHeader)

    header.Set("Content-Type", contentType)
    header.Set("Content-Transfer-Encoding", transferEncodingQuoted)

    partWriter, err := multipartWriter.CreatePart(header)
    if err != nil {
        return fmt.Errorf("failed to write text MIME part: %w", err)
    }

    quotedPrintableWriter := quotedprintable.NewWriter(partWriter)

    if _, err := io.WriteString(quotedPrintableWriter, normalizeCRLF(body)); err != nil {
        return fmt.Errorf("failed to write text MIME part: %w", err)
    }

    if err := quotedPrintableWriter.Close(); err != nil {
        return fmt.Errorf("failed to write text MIME part: %w", err)
    }

    return nil
}

//
// Write an attachment MIME part.
//
// Version:
//   - 2026-07-18: Added.
//
func writeAttachmentPart(multipartWriter *multipart.Writer, attachment internalTypes.Attachment) error {
    if multipartWriter == nil {
        return fmt.Errorf("failed to write attachment MIME part: missing required parameter: multipart_writer=null")
    }

    if err := attachment.Validate(); err != nil {
        return fmt.Errorf("failed to write attachment MIME part: %w", err)
    }

    contentType := stdmime.FormatMediaType(
        attachment.ContentType,
        map[string]string{
            "name": attachment.FileName,
        },
    )

    if contentType == "" {
        return fmt.Errorf("failed to write attachment MIME part: invalid parameter: content_type=%q", attachment.ContentType)
    }

    contentDisposition := stdmime.FormatMediaType(
        "attachment",
        map[string]string{
            "filename": attachment.FileName,
        },
    )

    if contentDisposition == "" {
        return fmt.Errorf("failed to write attachment MIME part: invalid parameter: file_name=%q", attachment.FileName)
    }

    header := make(textproto.MIMEHeader)

    header.Set("Content-Type", contentType)
    header.Set("Content-Disposition", contentDisposition)
    header.Set("Content-Transfer-Encoding", transferEncodingBase64)

    partWriter, err := multipartWriter.CreatePart(header)
    if err != nil {
        return fmt.Errorf("failed to write attachment MIME part: %w", err)
    }

    if err := writeBase64(partWriter, attachment.Data); err != nil {
        return fmt.Errorf("failed to write attachment MIME part: %w", err)
    }

    return nil
}

//
// Encode text using quoted-printable.
//
// Version:
//   - 2026-07-18: Added.
//
func encodeQuotedPrintable(value string) ([]byte, error) {
    var buffer bytes.Buffer

    quotedPrintableWriter := quotedprintable.NewWriter(&buffer)

    if _, err := io.WriteString(quotedPrintableWriter, normalizeCRLF(value)); err != nil {
        return nil, fmt.Errorf("failed to encode quoted-printable: %w", err)
    }

    if err := quotedPrintableWriter.Close(); err != nil {
        return nil, fmt.Errorf("failed to encode quoted-printable: %w", err)
    }

    if !bytes.HasSuffix(buffer.Bytes(), []byte("\r\n")) {
        buffer.WriteString("\r\n")
    }

    return buffer.Bytes(), nil
}

//
// Write Base64 data with RFC-compliant line wrapping.
//
// Version:
//   - 2026-07-18: Added.
//
func writeBase64(writer io.Writer, data []byte) error {
    if writer == nil {
        return fmt.Errorf("failed to write Base64 data: missing required parameter: writer=null")
    }

    encoded := make([]byte, base64.StdEncoding.EncodedLen(len(data)))

    base64.StdEncoding.Encode(encoded, data)

    for offset := 0; offset < len(encoded); offset += base64LineLength {
        end := offset + base64LineLength

        if end > len(encoded) {
            end = len(encoded)
        }

        if offset > 0 {
            if _, err := io.WriteString(writer, "\r\n"); err != nil {
                return fmt.Errorf("failed to write Base64 data: %w", err)
            }
        }

        if _, err := writer.Write(encoded[offset:end]); err != nil {
            return fmt.Errorf("failed to write Base64 data: %w", err)
        }
    }

    return nil
}

//
// Normalize line endings to CRLF.
//
// Version:
//   - 2026-07-18: Added.
//
func normalizeCRLF(value string) string {
    value = strings.ReplaceAll(value, "\r\n", "\n")
    value = strings.ReplaceAll(value, "\r", "\n")

    return strings.ReplaceAll(value, "\n", "\r\n")
}
