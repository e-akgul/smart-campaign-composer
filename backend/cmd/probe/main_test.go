package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeExitCodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			_, _ = w.Write([]byte("fine"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	cases := []struct {
		name string
		args []string
		want int
	}{
		{"2xx", []string{srv.URL + "/ok"}, 0},
		{"404", []string{srv.URL + "/missing"}, 1},
		{"404 with -any-status", []string{"-any-status", srv.URL + "/missing"}, 0},
		{"connection refused", []string{"-timeout", "1s", "http://127.0.0.1:1/"}, 1},
		{"no URL", nil, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := run(c.args, &out, &errOut); got != c.want {
				t.Fatalf("exit %d, want %d (stderr: %s)", got, c.want, errOut.String())
			}
		})
	}

	var out bytes.Buffer
	if run([]string{"-body", srv.URL + "/ok"}, &out, &bytes.Buffer{}) != 0 || out.String() != "fine" {
		t.Fatalf("-body printed %q", out.String())
	}
}
