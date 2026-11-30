package content

import (
	"errors"

	"scc/internal/textx"
)

// ErrRenderLimit means a message exceeds its limit even with every variable
// at its fallback (Y4): it fails with render_limit.
var ErrRenderLimit = errors.New("content: the message exceeds its limit with the fallbacks")

// Rendered is what goes out on a channel: the SMS text with its footer, or
// the e-mail subject and the body with the system lines.
type Rendered struct {
	Text    string `json:"text,omitempty"`
	Subject string `json:"subject,omitempty"`
	Body    string `json:"body,omitempty"`
}

// Message renders one recipient's message for sending (Y4, Y25, R9e, D15):
// the SMS with its footer, or the subject and the body with the campaign
// link and the unsubscribe line. A recipient whose values push a text over
// its limit gets every fallback instead; if even that does not fit, the
// message fails with ErrRenderLimit. The limits apply to the rendered text:
// the SMS with its footer, the subject, and the body without the two system
// lines.
func Message(channel string, tpl Content, values map[string]string, footer string, cta *string, unsubscribeURL string) (Rendered, error) {
	fallbacks := map[string]string{}
	for _, try := range []map[string]string{values, fallbacks} {
		if channel == "sms" {
			text := SMS(Render(tpl.SMSText, try), footer)
			if textx.Len(text) <= SMSLimit {
				return Rendered{Text: text}, nil
			}
			continue
		}
		subject, body := Render(tpl.EmailSubject, try), Render(tpl.EmailBody, try)
		if textx.Len(subject) <= SubjectLimit && textx.Len(body) <= BodyLimit {
			return Rendered{Subject: subject, Body: EmailBody(body, cta, unsubscribeURL)}, nil
		}
	}
	return Rendered{}, ErrRenderLimit
}
