package content_test

import (
	"errors"
	"strings"
	"testing"

	"scc/internal/content"
)

// Y4, Y25, R9e, D15: what goes out. The SMS carries its footer; the e-mail
// body ends with the campaign link and the unsubscribe line. A recipient
// whose value pushes a text over its limit gets the fallbacks; if even that
// does not fit, the message fails with render_limit.
func TestMessageRendersForSending(t *testing.T) {
	tpl := content.Content{
		SMSText:      "{{first_name}}, " + strings.Repeat("a", 120),
		EmailSubject: "{{first_name}}, sepetin seni bekliyor",
		EmailBody:    "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
	}
	values := map[string]string{"first_name": "Ayşe", "last_name": "Demir", "city": "İzmir"}
	cta := "https://shop.example.com/sepet"
	sms, err := content.Message("sms", tpl, values, "RET yaz 4609", nil, "")
	if err != nil || sms.Text != "Ayşe, "+strings.Repeat("a", 120)+"\nRET yaz 4609" || sms.Subject != "" || sms.Body != "" {
		t.Fatalf("sms: %+v %v", sms, err)
	}
	email, err := content.Message("email", tpl, values, "", &cta, "http://127.0.0.1:8088/abonelik-iptal/x")
	if err != nil || email.Subject != "Ayşe, sepetin seni bekliyor" ||
		email.Body != "Merhaba Ayşe,\n\nSepetin seni bekliyor.\n\n"+content.CTALine(cta)+"\n\n"+content.UnsubscribeLine("http://127.0.0.1:8088/abonelik-iptal/x") {
		t.Fatalf("email: %+v %v", email, err)
	}

	long := map[string]string{"first_name": strings.Repeat("Ş", 45)}
	sms, err = content.Message("sms", tpl, long, "", nil, "")
	if err != nil || !strings.HasPrefix(sms.Text, "Değerli Müşterimiz, ") {
		t.Fatalf("the fallback did not replace the long name: %+v %v", sms, err)
	}
	over := tpl
	over.SMSText = strings.Repeat("a", 150) + "{{first_name}}"
	if _, err := content.Message("sms", over, long, "", nil, ""); !errors.Is(err, content.ErrRenderLimit) {
		t.Fatalf("over the limit even with the fallback: %v", err)
	}
}
