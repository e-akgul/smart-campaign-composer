package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

func getStatus(t *testing.T, url string) (int, string) {
	t.Helper()
	res, err := http.Get(url) //nolint:noctx // test helper
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	b, _ := io.ReadAll(res.Body)
	var env struct {
		Error struct{ Code string } `json:"error"`
	}
	_ = json.Unmarshal(b, &env)
	return res.StatusCode, env.Error.Code
}

// R35e, S31: while the api's database is unreachable, requests get 503
// UNAVAILABLE, whether the pool's connections broke under it or new ones are
// refused, never 500; when the database is back the api answers again by
// itself.
func TestDatabaseOutageIsUnavailableNotInternal(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{NoWorker: true, Proxied: true})
	url := s.URL + "/api/campaigns"
	for range 3 { // fill the pool with open connections
		if code, _ := getStatus(t, url); code != 200 {
			t.Fatalf("before: %d", code)
		}
	}
	s.APIDB.Cut()
	for i := range 4 {
		if code, ec := getStatus(t, url); code != 503 || ec != "UNAVAILABLE" {
			t.Fatalf("request %d during the outage: %d %s", i, code, ec)
		}
	}
	if code, _ := getStatus(t, s.URL+"/readyz"); code != 503 {
		t.Fatalf("readyz during the outage: %d", code)
	}
	s.APIDB.Restore(t)
	waitOK := false
	for range 50 {
		if code, _ := getStatus(t, url); code == 200 {
			waitOK = true
			break
		}
	}
	if !waitOK {
		t.Fatal("the api did not recover after the outage")
	}
}
