package seed

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// goldenDigest pins the generator output for Version. When the generator
// changes on purpose, bump Version and update this value.
const goldenDigest = "6542cd2eba90e5c721e5be6dd88f3a6cbd61061dec2b168c3a97ae4c94bc1e21"

func generate(t *testing.T, n int) Dataset {
	t.Helper()
	ds, err := Generate(n)
	if err != nil {
		t.Fatal(err)
	}
	return ds
}

func TestGenerateIsDeterministicAndPinned(t *testing.T) {
	a, b := generate(t, 5000), generate(t, 5000)
	if a.Digest() != b.Digest() {
		t.Fatal("two runs produced different data")
	}
	if got := a.Digest(); got != goldenDigest {
		t.Fatalf("seed digest changed: got %s, want %s (bump Version if intended)", got, goldenDigest)
	}
}

func TestUsersDoNotDependOnCount(t *testing.T) {
	small, large := generate(t, 100), generate(t, 200)
	for i := range small.Users {
		if small.Users[i].ID != large.Users[i].ID || small.Users[i].FirstName != large.Users[i].FirstName {
			t.Fatalf("user %d differs between n=100 and n=200", small.Users[i].ID)
		}
	}
}

func TestGenerateRejectsTooFewUsers(t *testing.T) {
	if _, err := Generate(MinUsers - 1); err == nil {
		t.Fatal("want an error below MinUsers")
	}
}

func TestShapeOfTheData(t *testing.T) {
	ds := generate(t, 5000)
	if len(ds.Users) != 5000 {
		t.Fatalf("got %d users", len(ds.Users))
	}
	ids := map[int64]bool{}
	for _, e := range ds.Events {
		if ids[e.ID] {
			t.Fatalf("duplicate event id %d", e.ID)
		}
		ids[e.ID] = true
		if e.ID/1000 != e.UserID {
			t.Fatalf("event id %d does not belong to user %d", e.ID, e.UserID)
		}
	}
	for _, u := range ds.Users {
		if u.PhoneE164 != nil && !strings.HasPrefix(*u.PhoneE164, "+905000") {
			t.Fatalf("user %d has a phone outside the fictional block: %s", u.ID, *u.PhoneE164)
		}
		if u.EmailNorm != nil {
			domain := (*u.EmailNorm)[strings.LastIndexByte(*u.EmailNorm, '@')+1:]
			if domain != "example.com" && domain != "example.org" && domain != "example.net" {
				t.Fatalf("user %d has a non-reserved e-mail domain %q", u.ID, domain)
			}
		}
	}
}

// D11: no event age falls within one day of a window boundary, so "last N
// days" never depends on the hour the test runs.
func TestEventAgesAvoidWindowBoundaries(t *testing.T) {
	for _, e := range generate(t, 5000).Events {
		for _, days := range WindowBoundaries {
			b := time.Duration(days) * day
			if e.Ago >= b-day && e.Ago <= b+day {
				t.Fatalf("event %d is %s old, within a day of the %d-day boundary", e.ID, e.Ago, days)
			}
		}
		if e.Ago <= 0 || e.Ago >= 89*24*time.Hour {
			t.Fatalf("event %d has age %s", e.ID, e.Ago)
		}
	}
}

func TestEdgeCasesAreAtFixedIDs(t *testing.T) {
	ds := generate(t, 100)
	u := func(id int64) User { return ds.Users[id-1] }

	if c := u(1); !*c.SMSConsent || *c.EmailConsent {
		t.Error("user 1 must have SMS consent only")
	}
	if c := u(4); c.SMSConsent != nil || c.EmailConsent != nil {
		t.Error("user 4 must have unknown (NULL) consents")
	}
	if u(7).FirstName != "" {
		t.Error("user 7 must have an empty first name")
	}
	if n := utf8.RuneCountInString(u(8).FirstName); n != 40 {
		t.Errorf("user 8 first name has %d code points, want 40", n)
	}
	if !strings.Contains(u(11).FirstName, "<img") || u(12).FirstName != "{{last_name}}" {
		t.Error("users 11 and 12 carry HTML and template syntax")
	}
	if u(13).PhoneE164 != nil || u(14).PhoneRaw != nil || u(15).EmailNorm != nil || u(16).Email != nil {
		t.Error("users 13-16 have invalid or missing contacts")
	}
	if *u(17).PhoneE164 != *u(18).PhoneE164 {
		t.Error("users 17 and 18 share a phone")
	}
	if *u(19).Email == *u(20).Email || *u(19).EmailNorm != *u(20).EmailNorm {
		t.Error("users 19 and 20 differ only in e-mail case")
	}
}
