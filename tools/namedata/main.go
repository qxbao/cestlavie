// Command namedata imports official given-name counts and rebuilds the covered decade pools.
//
//	go -C tools run ./namedata -ssa /path/to/names.zip
//	go -C tools run ./namedata -ons-boys /path/to/boys.csv -ons-girls /path/to/girls.csv
package main

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type weightedName struct {
	Text   string `yaml:"text"`
	Weight int    `yaml:"weight"`
}

type counts map[int][2]map[string]int // birth year, then male/female

func (c counts) add(year, sex int, name string, n int) {
	pools, exists := c[year]
	if !exists {
		pools = [2]map[string]int{{}, {}}
		c[year] = pools
	}
	pools[sex][name] += n
}

func main() {
	root := flag.String("content", "../content", "content root")
	ssa := flag.String("ssa", "", "SSA national names.zip")
	boys := flag.String("ons-boys", "", "ONS boys' CSV with year,name,count header")
	girls := flag.String("ons-girls", "", "ONS girls' CSV with year,name,count header")
	flag.Parse()
	if err := run(*root, *ssa, *boys, *girls); err != nil {
		fmt.Fprintln(os.Stderr, "namedata:", err)
		os.Exit(1)
	}
}

func run(root, ssa, boys, girls string) error {
	if (boys == "") != (girls == "") || ssa == "" && boys == "" {
		return errors.New("provide -ssa, both ONS CSVs, or all three inputs")
	}
	if ssa != "" {
		c, err := readSSA(ssa)
		if err != nil {
			return err
		}
		if err := replacePeriods(root, "usa", "SSA national baby names (public domain)", c); err != nil {
			return err
		}
	}
	if boys != "" {
		c := counts{}
		for sex, path := range []string{boys, girls} {
			if err := readONS(c, path, sex); err != nil {
				return err
			}
		}
		return replacePeriods(root, "uk", "England and Wales ONS baby names (OGL v3)", c)
	}
	return nil
}

var ssaFile = regexp.MustCompile(`^yob([0-9]{4})\.txt$`)

func readSSA(path string) (counts, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = archive.Close() }()
	c := counts{}
	for _, f := range archive.File {
		match := ssaFile.FindStringSubmatch(f.Name)
		if match == nil {
			continue
		}
		year, _ := strconv.Atoi(match[1])
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		err = readSSAFile(c, year, csv.NewReader(rc))
		_ = rc.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	return c, nil
}

func readSSAFile(c counts, year int, r *csv.Reader) error {
	r.FieldsPerRecord = 3
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		n, err := strconv.Atoi(row[2])
		if row[0] == "" || row[1] != "F" && row[1] != "M" || err != nil || n <= 0 {
			return fmt.Errorf("invalid name count %v", row)
		}
		sex := 0
		if row[1] == "F" {
			sex = 1
		}
		c.add(year, sex, row[0], n)
	}
}

func readONS(c counts, path string, sex int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	r.FieldsPerRecord = 3
	head, err := r.Read()
	if err != nil {
		return err
	}
	if strings.TrimPrefix(strings.ToLower(strings.Join(head, ",")), "\uFEFF") != "year,name,count" {
		return fmt.Errorf("%s: expected year,name,count header", path)
	}
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		year, yearErr := strconv.Atoi(row[0])
		n, countErr := strconv.Atoi(row[2])
		if name := strings.TrimSpace(row[1]); yearErr == nil && year >= 1996 && countErr == nil && n > 0 && name != "" {
			c.add(year, sex, name, n)
		} else {
			return fmt.Errorf("%s: invalid name count %v", path, row)
		}
	}
}

type period struct {
	From      int    `yaml:"from"`
	To        int    `yaml:"to"`
	Thin      bool   `yaml:"thin,omitempty"`
	Source    string `yaml:"source,omitempty"`
	Estimated bool   `yaml:"estimated,omitempty"`
	Male      []any  `yaml:"male"`
	Female    []any  `yaml:"female"`
}

type sourceBook struct {
	Culture           string                      `yaml:"culture"`
	Source            string                      `yaml:"source"`
	Estimated         bool                        `yaml:"estimated"`
	Surnames          []any                       `yaml:"surnames"`
	Periods           []period                    `yaml:"periods"`
	Variants          []map[string]any            `yaml:"variants,omitempty"`
	HistoricalDecades map[int]map[string][]string `yaml:"historical_decades,omitempty"`
}

func replacePeriods(root, territory, source string, c counts) error {
	path := filepath.Join(root, "names", territory+".yml")
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var out sourceBook
	d := yaml.NewDecoder(bytes.NewReader(raw))
	d.KnownFields(true)
	if err := d.Decode(&out); err != nil {
		return err
	}
	years := slices.Sorted(maps.Keys(c))
	if len(years) == 0 || len(out.Periods) == 0 {
		return fmt.Errorf("%s: missing input data or estimate pools", territory)
	}
	from, to := out.Periods[0].From, out.Periods[len(out.Periods)-1].To
	lo, hi := max(from, years[0]), min(to, years[len(years)-1])
	if lo > hi {
		return fmt.Errorf("%s: no dataset years in the game's timeline", territory)
	}
	var periods []period
	for _, p := range out.Periods {
		if p.From < lo {
			p.To = min(p.To, lo-1)
			periods = append(periods, p)
		}
	}
	for start := lo; start <= hi; {
		end := min(start/10*10+9, hi)
		p, err := importDecade(c, start, end, source)
		if err != nil {
			return fmt.Errorf("%s: %w", territory, err)
		}
		periods = append(periods, p)
		start = end + 1
	}
	for _, p := range out.Periods {
		if p.To > hi {
			p.From = max(p.From, hi+1)
			periods = append(periods, p)
		}
	}
	out.Periods = periods
	out.Source = source + "; project estimates for surnames, community variants and years outside dataset coverage"
	out.Estimated = true
	data, err := yaml.Marshal(out)
	if err != nil {
		return err
	}
	const schema = "# yaml-language-server: $schema=../schema/names.schema.json\n"
	return os.WriteFile(path, append([]byte(schema), data...), 0o644)
}

func importDecade(c counts, start, end int, source string) (period, error) {
	p := period{From: start, To: end, Source: source}
	for sex, dst := range []*[]any{&p.Male, &p.Female} {
		total := map[string]int{}
		for year := start; year <= end; year++ {
			if len(c[year][sex]) == 0 {
				return period{}, fmt.Errorf("missing records in %d for sex %d", year, sex)
			}
			for name, n := range c[year][sex] {
				total[name] += n
			}
		}
		if len(total) < 80 {
			return period{}, fmt.Errorf("%d-%d sex %d has fewer than 80 names", start, end, sex)
		}
		p.Thin = p.Thin || len(total) < 150
		names := slices.Collect(maps.Keys(total))
		slices.SortFunc(names, func(a, b string) int {
			if total[a] != total[b] {
				return total[b] - total[a]
			}
			return strings.Compare(a, b)
		})
		// Retain the 200 most frequent names per sex, with their published counts.
		for _, name := range names[:min(200, len(names))] {
			*dst = append(*dst, weightedName{Text: name, Weight: total[name]})
		}
	}
	return p, nil
}
