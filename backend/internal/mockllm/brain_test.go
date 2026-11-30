package mockllm

import (
	"encoding/json"
	"testing"
)

var cities = []string{"istanbul", "ankara", "izmir", "eskisehir", "diyarbakir"}

func ruleJSON(t *testing.T, brief string) string {
	t.Helper()
	b, err := json.Marshal(segmentRule(brief, cities))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// R2b, Y2: the sample brief gives exactly the agreed rule.
func TestBrainSampleBrief(t *testing.T) {
	got := ruleJSON(t, "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.")
	want := `{"status":"ok","reason":"","conditions":[` +
		`{"field":"city","op":"in","values":["istanbul"]},` +
		`{"field":"cart_add_count","op":"gte","value":1,"window_days":30},` +
		`{"field":"purchase_count","op":"eq","value":0,"window_days":30}],` +
		`"unmapped":[],"channel_hint":"none"}`
	if got != want {
		t.Fatalf("sample brief:\n got %s\nwant %s", got, want)
	}
}

func TestBrainPatterns(t *testing.T) {
	for _, c := range []struct{ brief, want string }{
		{
			"İzmir ve Ankara'daki kullanıcılara son 2 haftada alışveriş yapanlara SMS ile teşekkür et.",
			`{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["izmir","ankara"]},` +
				`{"field":"purchase_count","op":"gte","value":1,"window_days":14}],"unmapped":[],"channel_hint":"sms"}`,
		},
		{
			"İstanbul dışındaki, son 3 ayda satın almamış kullanıcılara e-posta gönder.",
			`{"status":"ok","reason":"","conditions":[{"field":"city","op":"not_in","values":["istanbul"]},` +
				`{"field":"purchase_count","op":"eq","value":0,"window_days":90}],"unmapped":[],"channel_hint":"email"}`,
		},
		{
			// Criteria the fields cannot express are quoted, not dropped (R2c).
			"ESKİŞEHİR'deki 25-34 yaş arası kadın kullanıcılara SMS ve e-posta ile kampanya duyur.",
			`{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["eskisehir"]}],` +
				`"unmapped":["25-34 yaş arası","kadın"],"channel_hint":"both"}`,
		},
		{
			"Diyarbakır'da İngilizce konuşan ve sepete ürün ekleyen kullanıcılar",
			`{"status":"ok","reason":"","conditions":[{"field":"city","op":"in","values":["diyarbakir"]},` +
				`{"field":"language","op":"in","values":["en"]},` +
				`{"field":"cart_add_count","op":"gte","value":1,"window_days":30}],"unmapped":[],"channel_hint":"none"}`,
		},
	} {
		if got := ruleJSON(t, c.brief); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.brief, got, c.want)
		}
	}
}

// R2d, R29e: a brief with nothing the mock recognises is "uninterpretable",
// with a reason, and the directive is not part of the analysis.
func TestBrainDoesNotInvent(t *testing.T) {
	for _, brief := range []string{"🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂", "Merhaba, nasılsınız? Bugün hava çok güzel.", "Herkese gönder [mock:ok]"} {
		r := segmentRule(brief, cities)
		if r.Status != "uninterpretable" || r.Reason == "" || len(r.Conditions) != 0 {
			t.Errorf("%q: %+v", brief, r)
		}
	}
}
