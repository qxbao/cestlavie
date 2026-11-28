// Command contentcoverage measures how widely the content covers the game: cards per Territory,
// period, Territory × period, life stage, Pursuit, Occupation, Faith, World Line scenario, Afterlife
// Cosmology/Realm/Role, Life fact, file and scene tag, each against its catalog so empty items show.
// It feeds the content-coverage skill (.agents/skills/content-coverage).
//
//	go run ./contentcoverage ../content                     # text summary
//	go run ./contentcoverage -format json ../content        # the report as JSON
//	go run ./contentcoverage -out-dir ../docs/reports -template <report.html> ../content
//
// With -out-dir it writes content-coverage-<date>.json and .html there, compares against the latest
// earlier JSON in that directory, and prints the text summary.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	dataMark = "/*__COVERAGE_DATA__*/null"
	langMark = "__COVERAGE_LANG__"
)

func main() {
	format := flag.String("format", "text", "text | json | html (without -out-dir)")
	out := flag.String("out", "", "output file (default stdout; without -out-dir)")
	outDir := flag.String("out-dir", "", "write content-coverage-<date>.json and .html into this directory")
	tmpl := flag.String("template", "", "HTML template (needed for html output)")
	targets := flag.String("targets", "", "final content targets (YAML); empty = none")
	cmp := flag.String("compare", "auto", "earlier report JSON to compare with; auto = latest in -out-dir; none = skip")
	langFlag := flag.String("lang", "vi", "label language: vi | en")
	flag.Parse()
	dir := "content"
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	if err := run(dir, *format, *out, *outDir, *tmpl, *targets, *cmp, *langFlag, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "contentcoverage:", err)
		os.Exit(1)
	}
}

func run(dir, format, out, outDir, tmpl, targets, cmp, lang string, stdout io.Writer) error {
	if lang != "vi" && lang != "en" {
		return fmt.Errorf("unknown -lang %q", lang)
	}
	c, err := load(dir)
	if err != nil {
		return err
	}
	rep := build(c, lang)
	if targets != "" {
		t, err := loadTargets(targets)
		if err != nil {
			return err
		}
		applyTargets(rep, t)
	}
	now := time.Now()
	rep.Generated = now.Format("2006-01-02 15:04")
	stamp := "content-coverage-" + now.Format("2006-01-02")

	prevPath := cmp
	if cmp == "auto" {
		prevPath = ""
		if outDir != "" {
			prevPath = latestReport(outDir, stamp+".json")
		}
	} else if cmp == "none" {
		prevPath = ""
	}
	if prevPath != "" {
		raw, err := os.ReadFile(prevPath)
		if err != nil {
			return err
		}
		var prev Report
		if err := json.Unmarshal(raw, &prev); err != nil {
			return fmt.Errorf("%s: %w", prevPath, err)
		}
		compare(rep, &prev, filepath.Base(prevPath))
	}

	if outDir != "" {
		if tmpl == "" {
			return errors.New("-out-dir needs -template")
		}
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return err
		}
		js, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		jsonPath := filepath.Join(outDir, stamp+".json")
		if err := os.WriteFile(jsonPath, js, 0o644); err != nil {
			return err
		}
		page, err := renderHTML(rep, tmpl)
		if err != nil {
			return err
		}
		htmlPath := filepath.Join(outDir, stamp+".html")
		if err := os.WriteFile(htmlPath, page, 0o644); err != nil {
			return err
		}
		writeText(stdout, rep)
		fmt.Fprintf(stdout, "\nwrote %s\nwrote %s\n", jsonPath, htmlPath)
		return nil
	}

	var buf bytes.Buffer
	switch format {
	case "json":
		js, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		buf.Write(js)
		buf.WriteByte('\n')
	case "html":
		page, err := renderHTML(rep, tmpl)
		if err != nil {
			return err
		}
		buf.Write(page)
	case "text":
		writeText(&buf, rep)
	default:
		return fmt.Errorf("unknown -format %q", format)
	}
	if out == "" {
		_, err := stdout.Write(buf.Bytes())
		return err
	}
	return os.WriteFile(out, buf.Bytes(), 0o644)
}

// latestReport is the newest content-coverage-*.json in dir other than skip ("" if none).
func latestReport(dir, skip string) string {
	m, _ := filepath.Glob(filepath.Join(dir, "content-coverage-*.json"))
	sort.Strings(m)
	for i := len(m) - 1; i >= 0; i-- {
		if filepath.Base(m[i]) != skip {
			return m[i]
		}
	}
	return ""
}

// renderHTML puts the report's JSON into the template; the page draws itself from it.
func renderHTML(rep *Report, tmpl string) ([]byte, error) {
	if tmpl == "" {
		return nil, errors.New("html output needs -template")
	}
	page, err := os.ReadFile(tmpl)
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(page, []byte(dataMark)) {
		return nil, fmt.Errorf("%s has no %s placeholder", tmpl, dataMark)
	}
	js, err := json.Marshal(rep) // escapes <, > and & so it is safe inside <script>
	if err != nil {
		return nil, err
	}
	page = bytes.Replace(page, []byte(dataMark), js, 1)
	page = bytes.ReplaceAll(page, []byte(langMark), []byte(rep.Lang))
	return page, nil
}

// writeText prints the report for a terminal: totals, then each dimension as bars, gaps marked.
func writeText(w io.Writer, r *Report) {
	fmt.Fprintf(w, "Content coverage %s (content %s)\n", r.Generated, short(r.ContentVersion))
	if r.Previous != "" {
		fmt.Fprintf(w, "compared with %s\n", r.Previous)
	}
	fmt.Fprintf(w, "cards %d%s · reviewed %d · draft %d · sensitive %d · life %d · afterlife %d\n",
		r.Totals.Cards, delta(r.Totals.Delta), r.Totals.Reviewed, r.Totals.Draft, r.Totals.Sensitive, r.Totals.Life, r.Totals.Afterlife)
	fmt.Fprintf(w, "%s\n", r.Thresholds)
	if r.Progress > 0 {
		fmt.Fprintf(w, "progress to the final targets: %.1f%%\n", r.Progress)
	}
	for _, d := range r.Dimensions {
		goal := ""
		if d.Target > 0 {
			goal = fmt.Sprintf(" · target %d, %.1f%% reached, %d missing", d.Target, d.Progress, d.Missing)
		}
		fmt.Fprintf(w, "\n== %s [%s] median %.1f · empty %d · thin %d · distinct cards %d%s\n", d.Title, d.ID, d.Median, d.Empty, d.Thin, d.Distinct, goal)
		rows := append([]Row(nil), d.Rows...)
		sort.SliceStable(rows, func(i, j int) bool {
			if (rows[i].Key == AnyKey) != (rows[j].Key == AnyKey) {
				return rows[i].Key == AnyKey
			}
			return rows[i].Cards > rows[j].Cards
		})
		top := 1
		for _, row := range rows {
			if row.Key != AnyKey && row.Cards > top {
				top = row.Cards
			}
		}
		for _, row := range rows {
			n := min(row.Cards*24/top, 24)
			mark := ""
			if row.Flag != "" {
				mark = " <- " + row.Flag
			}
			bar := strings.Repeat("█", n) + strings.Repeat("·", 24-n)
			if row.Key == AnyKey {
				bar = strings.Repeat(" ", 24)
			}
			goal := ""
			if row.Target > 0 {
				goal = fmt.Sprintf("/%d", row.Target)
			}
			fmt.Fprintf(w, "  %-34s %s %5d%s%s%s\n", clip(row.Label+" ("+row.Key+")", 34), bar, row.Cards, goal, delta(row.Delta), mark)
		}
	}
	m := r.Matrix
	fmt.Fprintf(w, "\n== Territory × period\n  %-26s", "")
	for _, c := range m.Cols {
		fmt.Fprintf(w, " %10s", c.Key)
	}
	fmt.Fprintln(w)
	for i, row := range m.Rows {
		fmt.Fprintf(w, "  %-26s", clip(row.Key, 26))
		for j := range m.Cols {
			fmt.Fprintf(w, " %10d", m.Cells[i][j])
		}
		fmt.Fprintln(w)
	}
}

func delta(d *int) string {
	if d == nil || *d == 0 {
		return ""
	}
	return fmt.Sprintf(" (%+d)", *d)
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
