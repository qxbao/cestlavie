// Command contentlint checks the files in content/: schema (unknown keys, missing fields),
// broken references, condition expressions with syntax errors and the world data (every
// Territory–year present, Polity timelines without gap or overlap, shares summing to 1). Exits 1 on any error.
//
//	go run ./tools/contentlint ../content
//
// With -release it also fails on every card still marked draft (make content-release).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"

	"cestlavie/server/content"
	"cestlavie/server/content/review"
)

// listWording prints every wording warning (the -wording flag) instead of one count per rule.
var listWording bool

func main() {
	releaseMode := flag.Bool("release", false, "also fail on any card that is still a draft")
	flag.BoolVar(&listWording, "wording", false, "list every wording warning instead of a count per rule")
	flag.Parse()
	dir := "content"
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	lint := Lint
	if *releaseMode {
		lint = Release
	}
	if err := lint(dir, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Lint checks the content directory dir; it prints one line per error to w and returns an error if any.
func Lint(dir string, w interface{ Write([]byte) (int, error) }) error {
	return LintFS(os.DirFS(dir), dir, w)
}

// LintFS is Lint over any file system; dir only labels the reports.
func LintFS(fsys fs.FS, dir string, w interface{ Write([]byte) (int, error) }) error {
	b, err := content.Load(fsys)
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
	fmt.Fprintf(w, "OK %s: %d events, %d moments, %d afterlife moments, %d Territories %d–%d, version %s\n",
		dir, len(b.Events), len(b.Moments), len(b.AfterlifeMoments), len(b.World.Territories), b.World.From, b.World.To, b.Version)
	enforced, err := reportWording(b, w, listWording)
	if err != nil {
		return fmt.Errorf("contentlint: %w", err)
	}
	if enforced > 0 {
		return fmt.Errorf("contentlint: %d lines contradict their conditions in %s", enforced, dir)
	}
	return nil
}

// Release is Lint plus the release gate (review.Gate): sensitive cards human-reviewed, every other card
// at least checked, and a human-reviewed sample of each group.
func Release(dir string, w interface{ Write([]byte) (int, error) }) error {
	if err := Lint(dir, w); err != nil {
		return err
	}
	cards, err := review.List(dir)
	if err != nil {
		return fmt.Errorf("contentlint: %w", err)
	}
	problems, err := review.Gate(dir, cards)
	if err != nil {
		return fmt.Errorf("contentlint: %w", err)
	}
	for _, p := range problems {
		if p.Card != "" {
			fmt.Fprintf(w, "ERROR %s: %q %s\n", p.File, p.Card, p.Reason)
		} else {
			fmt.Fprintf(w, "ERROR %s\n", p.Reason)
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("contentlint: release blocked, %d problems over %d cards", len(problems), len(cards))
	}
	fmt.Fprintf(w, "OK release: %d cards pass the gate\n", len(cards))
	return nil
}
