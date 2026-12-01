// Package seed generates and loads the deterministic seed dataset (D11, R19).
//
// Timestamps are generated as offsets before an anchor. The loader turns them
// into absolute times using the database clock, and every migrate-seed run
// shifts them forward by the time elapsed since the anchor, so the sample
// brief ("last 30 days") keeps working on an old volume.
package seed

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"

	"scc/internal/textx"
)

// Dataset identity, stored in seed_meta. Bump Version whenever the generator
// output changes (the golden digest test enforces this).
//
//	1: first generator
//	2: probabilities as integer percentages instead of floating point
const (
	Version  = 2
	Seed     = 20261128
	MinUsers = 50
)

// Event types.
const (
	CartAdd  = "cart_add"
	Purchase = "purchase"
)

const day = 24 * time.Hour

// City is a row of the cities table.
type City struct {
	Code    string
	Display string
	Aliases []string
}

// User is a row of the users table with created_at as an offset.
type User struct {
	ID           int64
	FirstName    string
	LastName     string
	Email        *string
	EmailNorm    *string
	PhoneRaw     *string
	PhoneE164    *string
	CityCode     string
	Language     string
	SMSConsent   *bool
	EmailConsent *bool
	CreatedAgo   time.Duration
}

// Event is a row of the user_events table with occurred_at as an offset.
type Event struct {
	ID     int64
	UserID int64
	Type   string
	Ago    time.Duration
}

// Dataset is the full generated seed.
type Dataset struct {
	Cities []City
	Users  []User
	Events []Event
}

// Event ages avoid one day on either side of every window the brief language
// uses (7, 14, 30, 60 and 90 days), so "last N days" never depends on the hour
// the test runs (D11). Ages are whole seconds (see rng: no floating point).
var (
	recentSegments = [][2]time.Duration{{12 * time.Hour, 6 * day}, {8 * day, 13 * day}, {15 * day, 29 * day}}
	olderSegments  = [][2]time.Duration{{31 * day, 59 * day}, {61 * day, 89 * day}}
)

// WindowBoundaries are the windows, in days, that event ages keep away from.
var WindowBoundaries = []int{7, 14, 30, 60, 90}

// Generate builds the dataset for n users. Users 1..len(edgeCases) are fixed
// edge cases; the rest come from per-user random streams.
func Generate(n int) (Dataset, error) {
	if n < MinUsers {
		return Dataset{}, fmt.Errorf("seed needs at least %d users, got %d", MinUsers, n)
	}
	ds := Dataset{Cities: make([]City, 0, len(cityTable))}
	for _, cw := range cityTable {
		ds.Cities = append(ds.Cities, cw.city)
	}

	for i, ec := range edgeCases() {
		id := int64(i + 1)
		u := ec
		u.ID = id
		ds.Users = append(ds.Users, u)
		// Every edge case matches the sample brief: Istanbul, a cart add three
		// days ago and no purchase, so later tests exercise the filters.
		ds.Events = append(ds.Events, Event{ID: id*1000 + 1, UserID: id, Type: CartAdd, Ago: 3 * day})
	}

	for id := int64(len(ds.Users) + 1); id <= int64(n); id++ {
		r := userRNG(Seed, id)
		ds.Users = append(ds.Users, regularUser(r, id))
		ds.Events = append(ds.Events, regularEvents(r, id)...)
	}
	return ds, nil
}

func regularUser(r *rng, id int64) User {
	first := firstNames[r.intn(len(firstNames))]
	last := lastNames[r.intn(len(lastNames))]
	u := User{
		FirstName:  first,
		LastName:   last,
		CityCode:   pickCity(r),
		Language:   "tr",
		CreatedAgo: time.Duration(100+r.intn(900)) * day,
		ID:         id,
	}
	if r.chance(10) {
		u.Language = "en"
	}

	local := fold(first) + "." + fold(last) + strconv.FormatInt(id, 10)
	domain := emailDomains[r.intn(len(emailDomains))]
	switch x := r.percent(); {
	case x < 1: // missing
	case x < 3: // invalid
		u.Email = ptr(local + "-at-" + domain)
	default:
		u.Email = ptr(local + "@" + domain)
		u.EmailNorm = ptr(textx.LowerASCII(*u.Email))
	}

	e164 := PhoneE164(id)
	switch x := r.percent(); {
	case x < 2: // missing
	case x < 5: // invalid: too short
		u.PhoneRaw = ptr(fmt.Sprintf("0500 0%02d", id%100))
	default:
		u.PhoneRaw = ptr(phoneRaw(e164, r.intn(4)))
		u.PhoneE164 = ptr(e164)
	}

	u.SMSConsent = consent(r, 70, 22)
	u.EmailConsent = consent(r, 75, 18)
	return u
}

func regularEvents(r *rng, userID int64) []Event {
	var events []Event
	add := func(typ string, ago time.Duration) {
		events = append(events, Event{ID: userID*1000 + int64(len(events)+1), UserID: userID, Type: typ, Ago: ago})
	}

	recentCart := r.chance(35)
	if recentCart {
		for range 1 + r.intn(3) {
			add(CartAdd, age(r, recentSegments))
		}
	}
	purchasePct := 12
	if recentCart {
		purchasePct = 50
	}
	if r.chance(purchasePct) {
		add(Purchase, age(r, recentSegments))
	}
	if r.chance(60) {
		for range 1 + r.intn(3) {
			typ := CartAdd
			if r.chance(40) {
				typ = Purchase
			}
			add(typ, age(r, olderSegments))
		}
	}
	return events
}

func edgeCases() []User {
	t, f := ptr(true), ptr(false)
	base := func(first, last string) User {
		return User{
			FirstName:    first,
			LastName:     last,
			CityCode:     "istanbul",
			Language:     "tr",
			SMSConsent:   t,
			EmailConsent: t,
			CreatedAgo:   400 * day,
		}
	}
	withContacts := func(u User, id int64) User {
		local := fold(u.FirstName) + "." + fold(u.LastName) + strconv.FormatInt(id, 10)
		if fold(u.FirstName) == "" || strings.ContainsAny(local, "<>{}()=") {
			local = "edge.case" + strconv.FormatInt(id, 10)
		}
		u.Email = ptr(local + "@example.com")
		u.EmailNorm = ptr(textx.LowerASCII(*u.Email))
		e164 := PhoneE164(id)
		u.PhoneRaw = ptr(phoneRaw(e164, 0))
		u.PhoneE164 = ptr(e164)
		return u
	}

	cases := []User{
		{FirstName: "Selin", LastName: "Aksoy", SMSConsent: t, EmailConsent: f},                       // 1: SMS consent only
		{FirstName: "Emre", LastName: "Bulut", SMSConsent: f, EmailConsent: t},                        // 2: e-mail consent only
		{FirstName: "Gizem", LastName: "Tekin", SMSConsent: f, EmailConsent: f},                       // 3: no consent
		{FirstName: "Kerem", LastName: "Ünal", SMSConsent: nil, EmailConsent: nil},                    // 4: consent unknown (NULL)
		{FirstName: "Pınar", LastName: "Keskin", SMSConsent: nil, EmailConsent: t},                    // 5: SMS consent unknown
		{FirstName: "Onur", LastName: "Özer", SMSConsent: t, EmailConsent: nil},                       // 6: e-mail consent unknown
		{FirstName: "", LastName: "Yılmaz", SMSConsent: t, EmailConsent: t},                           // 7: empty first name
		{FirstName: LongFirstName, LastName: "Kaya", SMSConsent: t, EmailConsent: t},                  // 8: 40 code points
		{FirstName: "Çağrı", LastName: "Şenöztürk", SMSConsent: t, EmailConsent: t},                   // 9: Turkish letters
		{FirstName: "Ayşe 🌸", LastName: "Demir", SMSConsent: t, EmailConsent: t},                      // 10: emoji
		{FirstName: "<img src=x onerror=alert(1)>", LastName: "Test", SMSConsent: t, EmailConsent: t}, // 11: HTML
		{FirstName: "{{last_name}}", LastName: "Şablon", SMSConsent: t, EmailConsent: t},              // 12: template syntax
		{FirstName: "Barış", LastName: "Kurt", SMSConsent: t, EmailConsent: t},                        // 13: invalid phone
		{FirstName: "Derya", LastName: "Koç", SMSConsent: t, EmailConsent: t},                         // 14: no phone
		{FirstName: "Hasan", LastName: "Polat", SMSConsent: t, EmailConsent: t},                       // 15: invalid e-mail
		{FirstName: "Sevgi", LastName: "Acar", SMSConsent: t, EmailConsent: t},                        // 16: no e-mail
		{FirstName: "Murat", LastName: "Turan", SMSConsent: t, EmailConsent: t},                       // 17: shares a phone with 18
		{FirstName: "Elif", LastName: "Turan", SMSConsent: t, EmailConsent: t},                        // 18: shares a phone with 17
		{FirstName: "Deniz", LastName: "Kaya", SMSConsent: t, EmailConsent: t},                        // 19: e-mail differs from 20 only in case
		{FirstName: "Deniz", LastName: "Kaya", SMSConsent: t, EmailConsent: t},                        // 20
	}

	out := make([]User, len(cases))
	for i, c := range cases {
		id := int64(i + 1)
		u := base(c.FirstName, c.LastName)
		u.SMSConsent, u.EmailConsent = c.SMSConsent, c.EmailConsent
		u = withContacts(u, id)
		switch id {
		case 13:
			u.PhoneRaw, u.PhoneE164 = ptr("12345"), nil
		case 14:
			u.PhoneRaw, u.PhoneE164 = nil, nil
		case 15:
			u.Email, u.EmailNorm = ptr("hasan.polat-at-example.com"), nil
		case 16:
			u.Email, u.EmailNorm = nil, nil
		case 18:
			shared := PhoneE164(17)
			u.PhoneRaw, u.PhoneE164 = ptr(phoneRaw(shared, 1)), ptr(shared)
		case 19:
			u.Email, u.EmailNorm = ptr("Deniz.Kaya@Example.com"), ptr("deniz.kaya@example.com")
			u.Language = "en"
		case 20:
			u.Email, u.EmailNorm = ptr("deniz.kaya@example.com"), ptr("deniz.kaya@example.com")
		}
		out[i] = u
	}
	return out
}

// PhoneE164 returns the fictional number of a user. All seed numbers are in
// +90 500 0xx xx xx. The mobile prefix 500 is allocated to no operator (BTK's
// public numbering report of 2026-11-30 lists 501, 505-507, 530-549 and
// others, never 500; D11, R19f); no official fictional block exists for
// Turkey. No message is ever sent to these numbers; the mock provider
// receives them.
func PhoneE164(id int64) string { return fmt.Sprintf("+905000%06d", id%1_000_000) }

func phoneRaw(e164 string, style int) string {
	n := strings.TrimPrefix(e164, "+90") // 10 digits: 500 0dd dd dd
	switch style {
	case 0:
		return "+90 " + n[0:3] + " " + n[3:6] + " " + n[6:8] + " " + n[8:10]
	case 1:
		return "0" + n[0:3] + " " + n[3:6] + " " + n[6:8] + " " + n[8:10]
	case 2:
		return n
	}
	return e164
}

func pickCity(r *rng) string {
	total := 0
	for _, cw := range cityTable {
		total += cw.weight
	}
	x := r.intn(total)
	for _, cw := range cityTable {
		if x < cw.weight {
			return cw.city.Code
		}
		x -= cw.weight
	}
	return cityTable[0].city.Code
}

// consent returns true, false or nil (unknown) with the given percentages.
func consent(r *rng, pctTrue, pctFalse int) *bool {
	switch x := r.percent(); {
	case x < pctTrue:
		return ptr(true)
	case x < pctTrue+pctFalse:
		return ptr(false)
	}
	return nil
}

// age picks a whole number of seconds uniformly from the given segments.
func age(r *rng, segments [][2]time.Duration) time.Duration {
	var total uint64
	for _, s := range segments {
		total += uint64((s[1] - s[0]) / time.Second)
	}
	x := r.next() % total
	for _, s := range segments {
		width := uint64((s[1] - s[0]) / time.Second)
		if x < width {
			return s[0] + time.Duration(x)*time.Second
		}
		x -= width
	}
	return segments[0][0]
}

func fold(s string) string {
	var b strings.Builder
	for _, r := range s {
		if a, ok := asciiFold[r]; ok {
			b.WriteString(a)
			continue
		}
		if r < 128 {
			b.WriteRune(r)
		}
	}
	return textx.LowerASCII(strings.ReplaceAll(b.String(), " ", ""))
}

func ptr[T any](v T) *T { return &v }

// Digest is a SHA-256 over a canonical encoding of the dataset, with
// timestamps as offsets. A golden test pins it.
func (d Dataset) Digest() string {
	h := sha256.New()
	str := func(p *string) string {
		if p == nil {
			return "\x00"
		}
		return *p
	}
	boolean := func(p *bool) string {
		if p == nil {
			return "\x00"
		}
		return strconv.FormatBool(*p)
	}
	for _, c := range d.Cities {
		fmt.Fprintf(h, "c\x1f%s\x1f%s\x1f%s\n", c.Code, c.Display, strings.Join(c.Aliases, ","))
	}
	for _, u := range d.Users {
		fmt.Fprintf(h, "u\x1f%d\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%s\x1f%d\n",
			u.ID, u.FirstName, u.LastName, str(u.Email), str(u.EmailNorm), str(u.PhoneRaw), str(u.PhoneE164),
			u.CityCode, u.Language, boolean(u.SMSConsent), boolean(u.EmailConsent), int64(u.CreatedAgo/time.Second))
	}
	for _, e := range d.Events {
		fmt.Fprintf(h, "e\x1f%d\x1f%d\x1f%s\x1f%d\n", e.ID, e.UserID, e.Type, int64(e.Ago/time.Second))
	}
	return hex.EncodeToString(h.Sum(nil))
}
