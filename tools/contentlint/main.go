// Command contentlint checks the files in content/: schema (unknown keys, missing fields),
// broken references and condition expressions with syntax errors. Exits 1 on any error.
//
//	go run ./tools/contentlint ../content
package main

import (
	"errors"
	"fmt"
	"os"

	"cestlavie/server/content"
)

func main() {
	dir := "content"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := Lint(dir, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Lint checks the content directory dir; it prints one line per error to w and returns an error if any.
func Lint(dir string, w interface{ Write([]byte) (int, error) }) error {
	b, err := content.Load(os.DirFS(dir))
	if err != nil {
		var multi interface{ Unwrap() []error }
		if errors.As(err, &multi) {
			for _, e := range multi.Unwrap() {
				fmt.Fprintf(w, "ERROR %v\n", e)
			}
			return fmt.Errorf("contentlint: %d errors in %s", len(multi.Unwrap()), dir)
		}
		return fmt.Errorf("contentlint: %w", err)
	}
	fmt.Fprintf(w, "OK %s: %d events, version %s\n", dir, len(b.Events), b.Version)
	return nil
}
