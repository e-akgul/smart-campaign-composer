// Command scrub reports secrets and personal data in files (R50d).
//
//	scrub PATH...
//
// It exits 1 when anything is found. Output is masked.
package main

import (
	"fmt"
	"os"

	"scc/internal/devtools/scrub"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: scrub PATH...")
		os.Exit(2)
	}
	findings, err := scrub.ScanPaths(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "scrub: %v\n", err)
		os.Exit(2)
	}
	for _, f := range findings {
		fmt.Println(f)
	}
	if len(findings) > 0 {
		fmt.Fprintf(os.Stderr, "scrub: %d finding(s)\n", len(findings))
		os.Exit(1)
	}
	fmt.Println("scrub: 0 findings")
}
