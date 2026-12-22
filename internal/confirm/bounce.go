package confirm

import (
	"bufio"
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"net/textproto"
	"strings"

	"github.com/ifaizk5/email-verifier/internal/verify"
)

// parseBounce reads a delivery report (RFC 3464) and returns the failed recipients in
// lowercase. Anything else, such as a notice that delivery is delayed, returns nothing.
func parseBounce(content []byte) map[string]verify.Bounce {
	message, err := mail.ReadMessage(bytes.NewReader(content))
	if err != nil {
		return nil
	}
	kind, parameters, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil || kind != "multipart/report" {
		return nil
	}
	parts := multipart.NewReader(message.Body, parameters["boundary"])
	for {
		part, err := parts.NextPart()
		if err != nil {
			return nil
		}
		if kind, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type")); kind == "message/delivery-status" {
			return failedRecipients(part)
		}
	}
}

// failedRecipients reads one block of fields per recipient, after a block about the message.
func failedRecipients(status io.Reader) map[string]verify.Bounce {
	failed := map[string]verify.Bounce{}
	reader := textproto.NewReader(bufio.NewReader(status))
	for {
		fields, err := reader.ReadMIMEHeader()
		recipient := strings.ToLower(valueOf(fields.Get("Final-Recipient")))
		if recipient != "" && strings.EqualFold(fields.Get("Action"), "failed") {
			failed[recipient] = verify.Bounce{
				Host:   firstWord(valueOf(fields.Get("Remote-MTA"))),
				Status: firstWord(fields.Get("Status")),
				Text:   valueOf(fields.Get("Diagnostic-Code")),
			}
		}
		if err != nil {
			return failed
		}
	}
}

// valueOf drops the type in front of a value, as in "rfc822; person@example.com".
func valueOf(field string) string {
	_, value, hasType := strings.Cut(field, ";")
	if !hasType {
		return strings.TrimSpace(field)
	}
	return strings.Trim(strings.TrimSpace(value), "<>")
}

func firstWord(text string) string {
	word, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	return word
}
