package mockprovider_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/mockprovider"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

type answer struct {
	status int
	header http.Header
	body   map[string]any
}

func (a answer) code() string {
	e, _ := a.body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

func start(t *testing.T, cfg mockprovider.Config) (*testdb.DB, string) {
	t.Helper()
	d := testdb.Seeded(t)
	if cfg.StaleAfter == 0 {
		cfg.StaleAfter = 30 * time.Second
	}
	if cfg.HoldMax == 0 {
		cfg.HoldMax = 2 * time.Second
	}
	srv := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: testkit.Discard(), DB: d.Mock, Config: cfg}))
	t.Cleanup(srv.Close)
	return d, srv.URL
}

func post(t *testing.T, base, channel, key, body string, timeout time.Duration) answer {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/"+channel+"/messages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return answer{}
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	a := answer{status: res.StatusCode, header: res.Header}
	_ = json.Unmarshal(raw, &a.body)
	return a
}

func get(t *testing.T, url string) answer {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	a := answer{status: res.StatusCode}
	_ = json.Unmarshal(raw, &a.body)
	return a
}

func outcomes(t *testing.T, d *testdb.DB) map[string]int {
	t.Helper()
	rows, err := d.Admin.Query(context.Background(), `SELECT outcome, count(*) FROM mock_provider.request_log GROUP BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var o string
		var n int
		_ = rows.Scan(&o, &n)
		out[o] = n
	}
	return out
}

func sms(to, text string) string {
	b, _ := json.Marshal(map[string]string{"to": to, "text": text})
	return string(b)
}

// pad writes n with at least width digits.
func pad(n, width int) string {
	s := strconv.Itoa(n)
	for len(s) < width {
		s = "0" + s
	}
	return s
}

// Contact-like values are built at run time, never written as literals.
var phone = "+90555" + pad(1234, 7)

// D3, Y9, R18d: a key is accepted once; the same request again gets the same
// id; another body under the same key is refused as our error.
func TestAcceptOnceThenReplay(t *testing.T) {
	d, base := start(t, mockprovider.Config{})
	a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
	id, _ := a.body["id"].(string)
	if a.status != 200 || !strings.HasPrefix(id, "pm_") {
		t.Fatalf("first: %+v", a)
	}
	b := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
	if b.status != 200 || b.body["id"] != id || b.body["replayed"] != true {
		t.Fatalf("replay: %+v", b)
	}
	if c := post(t, base, "sms", "k1", sms(phone, "Başka"), 2*time.Second); c.status != 422 || c.code() != "payload_mismatch" {
		t.Fatalf("other body: %+v", c)
	}
	if o := outcomes(t, d); o["accepted"] != 1 || o["replayed"] != 1 || o["payload_mismatch"] != 1 {
		t.Fatalf("log %v", o)
	}
}

// S16: the same key while the first request is still processing gets 409.
func TestSameKeyWhileProcessingIs409(t *testing.T) {
	d, base := start(t, mockprovider.Config{LatencyMin: 300 * time.Millisecond, LatencyMax: 301 * time.Millisecond})
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		status []int
	)
	ask := func() {
		defer wg.Done()
		a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
		mu.Lock()
		status = append(status, a.status)
		mu.Unlock()
	}
	wg.Add(2)
	go ask()
	// The second request comes once the first holds the key.
	waitFor(t, d, `SELECT count(*) FROM mock_provider.reservations WHERE key = 'k1' AND status = 'processing'`)
	go ask()
	wg.Wait()
	if len(status) != 2 || status[0]+status[1] != 200+409 {
		t.Fatalf("statuses %v", status)
	}
}

// R18d, S30: a reservation still processing after 30 s is taken over; the
// old holder can no longer accept.
func TestStaleReservationTakeover(t *testing.T) {
	d, base := start(t, mockprovider.Config{})
	ctx := context.Background()
	old := "00000000-0000-4000-8000-0000000000aa"
	if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
		(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload)
		VALUES ('k1', 'sms', sha256('x'::bytea), $1, 'processing', clock.app_now(), $2, '{}')`, old, phone); err != nil {
		t.Fatal(err)
	}
	if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 409 || a.code() != "in_progress" {
		t.Fatalf("fresh reservation: %+v", a)
	}
	d.Advance(t, 31*time.Second)
	if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 200 {
		t.Fatalf("takeover: %+v", a)
	}
	var n int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM mock_provider.reservations
		WHERE key = 'k1' AND status = 'accepted' AND reservation_token <> $1`, old).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the old holder still owns the key (%v)", err)
	}
}

// R18d, S30, B6: when a key is taken over, the old holder's late acceptance
// is refused (409, logged late_accept_rejected): one key, one acceptance.
func TestLateAcceptAfterTakeoverIsRejected(t *testing.T) {
	d, base := start(t, mockprovider.Config{LatencyMin: 800 * time.Millisecond, LatencyMax: 801 * time.Millisecond})
	first := make(chan answer, 1)
	go func() { first <- post(t, base, "sms", "k1", sms(phone, "Merhaba"), 5*time.Second) }()
	waitFor(t, d, `SELECT count(*) FROM mock_provider.reservations WHERE key = 'k1' AND status = 'processing'`)
	// The first holder looks stuck: 31 s later the key is taken over.
	d.Advance(t, 31*time.Second)
	second := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 5*time.Second)
	old := <-first
	if old.status != 409 || old.code() != "in_progress" {
		t.Fatalf("the old holder's late acceptance: %+v", old)
	}
	if second.status != 200 {
		t.Fatalf("the takeover: %+v", second)
	}
	if o := outcomes(t, d); o["late_accept_rejected"] != 1 || o["accepted"] != 1 {
		t.Fatalf("log %v", o)
	}
	var n int
	if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM mock_provider.reservations
		WHERE key = 'k1' AND status = 'accepted'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("%d acceptances (%v)", n, err)
	}
}

// waitFor waits until a count query gives at least one row.
func waitFor(t *testing.T, d *testdb.DB, sql string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		var n int
		if err := d.Admin.QueryRow(context.Background(), sql).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		time.Sleep(5 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	t.Fatalf("still nothing after 5 s: %s", sql)
}

// R18c, R18f: faults are a pure function of the seed, the key and the
// attempt, at the configured rates.
func TestFaultRollIsDeterministic(t *testing.T) {
	cfg := mockprovider.Config{Percent5xx: 5, Percent429: 3, PercentTimeout: 1, Seed: 20261128}
	got := map[mockprovider.Fault]int{}
	for i := 0; i < 20000; i++ {
		key := "key-" + strconv.Itoa(i)
		f := mockprovider.Roll(cfg, key, 1)
		if f != mockprovider.Roll(cfg, key, 1) {
			t.Fatal("not deterministic")
		}
		got[f]++
	}
	for f, want := range map[mockprovider.Fault]float64{mockprovider.Fault5xx: 5, mockprovider.Fault429: 3, mockprovider.FaultTimeout: 1} {
		if pct := float64(got[f]) / 200; pct < want-0.6 || pct > want+0.6 {
			t.Errorf("fault %d at %.2f%%, want %.0f%%", f, pct, want)
		}
	}
	other := cfg
	other.Seed++
	same := 0
	for i := 0; i < 1000; i++ {
		key := "key-" + strconv.Itoa(i)
		if mockprovider.Roll(cfg, key, 1) == mockprovider.Roll(other, key, 1) {
			same++
		}
	}
	if same == 1000 {
		t.Error("the seed changes nothing")
	}
}

// R18b, user request: the provider's own "too fast" 429 is logged as
// rate_limited, apart from its injected 429s; the bodies tell them apart.
func TestOwnLimitIsLoggedApartFromInjected429(t *testing.T) {
	plan := func(key string, attempt int) mockprovider.Fault {
		if strings.HasPrefix(key, "f") {
			return mockprovider.Fault429
		}
		return mockprovider.FaultNone
	}
	d, base := start(t, mockprovider.Config{RateLimit: 5, Plan: plan})
	limited := 0
	for i := 0; i < 8; i++ {
		a := post(t, base, "sms", "k"+strconv.Itoa(i), sms(phone, "Merhaba"), 2*time.Second)
		switch {
		case a.status == 429 && a.code() == "rate_limited" && a.header.Get("Retry-After") != "":
			limited++
		case a.status != 200:
			t.Fatalf("request %d: %+v", i, a)
		}
	}
	if limited != 3 {
		t.Fatalf("%d of 8 limited at 5/s", limited)
	}
	time.Sleep(1100 * time.Millisecond) //nolint:forbidigo // the provider's own 1 s rate window must pass
	if a := post(t, base, "sms", "f1", sms(phone, "Merhaba"), 2*time.Second); a.status != 429 || a.code() != "injected_429" || a.header.Get("Retry-After") == "" {
		t.Fatalf("injected 429: %+v", a)
	}
	if o := outcomes(t, d); o["rate_limited"] != 3 || o["fault_429"] != 1 {
		t.Fatalf("log %v", o)
	}
}

// R15a: the log records when a request arrived, not when it was answered.
func TestArrivalTimeIsLogged(t *testing.T) {
	d, base := start(t, mockprovider.Config{LatencyMin: 400 * time.Millisecond, LatencyMax: 401 * time.Millisecond})
	ctx := context.Background()
	var before time.Time
	if err := d.Admin.QueryRow(ctx, `SELECT clock.app_now()`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 200 {
		t.Fatalf("send: %+v", a)
	}
	var at time.Time
	if err := d.Admin.QueryRow(ctx, `SELECT received_at FROM mock_provider.request_log WHERE key = 'k1'`).Scan(&at); err != nil {
		t.Fatal(err)
	}
	if lag := at.Sub(before); lag > 200*time.Millisecond {
		t.Fatalf("logged %v after the request started", lag)
	}
}

// S23: accepted, but answered too late; the retry gets the same id.
func TestTimeoutAfterAcceptThenReplay(t *testing.T) {
	plan := func(key string, attempt int) mockprovider.Fault {
		if attempt == 1 {
			return mockprovider.FaultTimeout
		}
		return mockprovider.FaultNone
	}
	d, base := start(t, mockprovider.Config{Plan: plan})
	if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 300*time.Millisecond); a.status != 0 {
		t.Fatalf("answered in time: %+v", a)
	}
	b := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second)
	if b.status != 200 || b.body["replayed"] != true {
		t.Fatalf("retry: %+v", b)
	}
	if o := outcomes(t, d); o["timeout_after_accept"] != 1 || o["replayed"] != 1 {
		t.Fatalf("log %v", o)
	}
}

// R18e: the status of a key and the inspection summary.
func TestStatusAndInspection(t *testing.T) {
	_, base := start(t, mockprovider.Config{})
	if a := post(t, base, "sms", "k1", sms(phone, "Merhaba"), 2*time.Second); a.status != 200 {
		t.Fatalf("send: %+v", a)
	}
	email, _ := json.Marshal(map[string]string{"to": "ayse" + "@" + "example.com", "subject": "Konu", "body": "Gövde"})
	if a := post(t, base, "email", "k2", string(email), 2*time.Second); a.status != 200 {
		t.Fatalf("send: %+v", a)
	}
	if s := get(t, base+"/v1/messages/k1"); s.status != 200 || s.body["status"] != "accepted" || s.body["id"] == nil {
		t.Fatalf("status: %+v", s)
	}
	if s := get(t, base+"/v1/messages/nope"); s.status != 404 || s.body["status"] != "not_found" {
		t.Fatalf("unknown key: %+v", s)
	}
	in := get(t, base+"/v1/inspect")
	ch, _ := in.body["channels"].(map[string]any)
	smsc, _ := ch["sms"].(map[string]any)
	if in.status != 200 || smsc["accepted"] != float64(1) || smsc["duplicate_addresses"] != float64(0) || smsc["peak_per_second"] == nil {
		t.Fatalf("inspect: %+v", in.body)
	}
}

// Architecture §7.4: a request without a key or with a bad body is refused;
// an address that is no address is a permanent rejection.
func TestValidation(t *testing.T) {
	_, base := start(t, mockprovider.Config{})
	if a := post(t, base, "sms", "", sms(phone, "x"), 2*time.Second); a.status != 400 || a.code() != "bad_request" {
		t.Fatalf("no key: %+v", a)
	}
	if a := post(t, base, "sms", "k1", `{"to":`, 2*time.Second); a.status != 400 {
		t.Fatalf("broken JSON: %+v", a)
	}
	if a := post(t, base, "sms", "k2", sms("0555"+pad(1234567, 7), "x"), 2*time.Second); a.status != 422 || a.code() != "invalid_recipient" {
		t.Fatalf("not E.164: %+v", a)
	}
	bad, _ := json.Marshal(map[string]string{"to": "not-an-address", "subject": "s", "body": "b"})
	if a := post(t, base, "email", "k3", string(bad), 2*time.Second); a.status != 422 || a.code() != "invalid_recipient" {
		t.Fatalf("not an e-mail: %+v", a)
	}
}

// S29, D3: the provider restarts; its key store is in Postgres, so the new
// process answers a repeated key from the first acceptance.
func TestRestartedProviderKeepsItsKeys(t *testing.T) {
	d, base := start(t, mockprovider.Config{})
	a := post(t, base, "sms", "k-restart", sms(phone, "Merhaba"), 2*time.Second)
	if a.status != 200 {
		t.Fatalf("first: %+v", a)
	}
	again := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{
		Log: testkit.Discard(), DB: d.Mock, Config: mockprovider.Config{StaleAfter: 30 * time.Second, HoldMax: 2 * time.Second},
	}))
	t.Cleanup(again.Close)
	b := post(t, again.URL, "sms", "k-restart", sms(phone, "Merhaba"), 2*time.Second)
	if b.status != 200 || b.body["id"] != a.body["id"] || b.body["replayed"] != true {
		t.Fatalf("after the restart: %+v", b)
	}
	if o := outcomes(t, d); o["accepted"] != 1 || o["replayed"] != 1 {
		t.Fatalf("log %v", o)
	}
}

// R15a, D24 (phase 5 decision): the arrival time in the request log is the
// moment the request arrived, also when the provider then waits for a
// database connection to write its log line. The old stamp (the statement's
// start minus a duration measured before that wait) moved the arrival by the
// wait and made busy seconds look busier than they were.
func TestArrivalTimeIgnoresTheWaitForTheDatabase(t *testing.T) {
	d := testdb.Seeded(t)
	pool := d.Connect(t, d.MockInfo, 1) // one connection: the test can hold it
	srv := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: testkit.Discard(), DB: pool, Config: mockprovider.Config{
		LatencyMin: 300 * time.Millisecond, LatencyMax: 301 * time.Millisecond, StaleAfter: 30 * time.Second, HoldMax: 2 * time.Second,
	}}))
	t.Cleanup(srv.Close)
	ctx := context.Background()
	var before time.Time
	if err := d.Admin.QueryRow(ctx, `SELECT clock.app_now()`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	done := make(chan answer, 1)
	go func() { done <- post(t, srv.URL, "sms", "k-wait", sms(phone, "Merhaba"), 5*time.Second) }()
	// While the provider sleeps its latency, take its only connection for
	// 700 ms: its final statement has to wait for it.
	time.Sleep(100 * time.Millisecond) //nolint:forbidigo // let the provider enter its latency before the connection is taken
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(700 * time.Millisecond) //nolint:forbidigo // hold the only connection for a fixed time
	conn.Release()
	if a := <-done; a.status != 200 {
		t.Fatalf("send: %+v", a)
	}
	var at time.Time
	if err := d.Admin.QueryRow(ctx, `SELECT received_at FROM mock_provider.request_log WHERE key = 'k-wait'`).Scan(&at); err != nil {
		t.Fatal(err)
	}
	if lag := at.Sub(before); lag < 0 || lag > 100*time.Millisecond {
		t.Fatalf("logged %v after the request was sent, want its arrival (< 100 ms)", lag)
	}
}
