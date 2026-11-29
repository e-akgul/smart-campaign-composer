// Command docscheck verifies that every make target mentioned in the docs
// exists in the Makefile (R49b).
//
//	docscheck REPO_ROOT
package main

import (
	"fmt"
	"os"

	"scc/internal/devtools/docscheck"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: docscheck REPO_ROOT")
		os.Exit(2)
	}
	problems, err := docscheck.Check(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "docscheck: %v\n", err)
		os.Exit(2)
	}
	for _, p := range problems {
		fmt.Println(p)
	}
	if len(problems) > 0 {
		os.Exit(1)
	}
	fmt.Println("docscheck: all make targets in the docs exist")
}
