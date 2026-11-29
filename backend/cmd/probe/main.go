// Command probe is a tiny HTTP client for distroless images, which have no
// shell, curl or wget. Compose healthchecks and `docker compose exec` checks
// use it.
//
//	probe [-timeout 2s] [-body] [-any-status] URL
//
// It exits 0 on a 2xx response (or on any HTTP response with -any-status,
// which turns it into a connectivity check) and 1 otherwise.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.SetOutput(stderr)
	timeout := fs.Duration("timeout", 2*time.Second, "request timeout")
	printBody := fs.Bool("body", false, "print the response body (at most 1 MiB)")
	anyStatus := fs.Bool("any-status", false, "succeed on any HTTP response (connectivity check)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: probe [-timeout 2s] [-body] [-any-status] URL")
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fs.Arg(0), nil)
	if err != nil {
		fmt.Fprintf(stderr, "probe: %v\n", err)
		return 2
	}
	// No proxy from the environment: probes must reach exactly the given URL.
	client := &http.Client{Transport: &http.Transport{Proxy: nil}}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "probe: %v\n", err)
		return 1
	}
	defer func() { _ = resp.Body.Close() }()

	if *printBody {
		_, _ = io.Copy(stdout, io.LimitReader(resp.Body, 1<<20))
	}
	if *anyStatus || resp.StatusCode/100 == 2 {
		return 0
	}
	fmt.Fprintf(stderr, "probe: unexpected status %d\n", resp.StatusCode)
	return 1
}
