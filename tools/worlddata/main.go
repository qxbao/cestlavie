// Command worlddata downloads the raw world-data sources and rebuilds the Territory–year tables
// in content/world/ from them.
//
//	cd tools
//	go run ./worlddata fetch            # download raw files into worlddata/.cache (not committed)
//	go run ./worlddata build            # write ../content/world/<territory>.yml
//
// Raw files are pinned by SHA-256 in worlddata/sources.lock, so a rebuild is reproducible byte
// for byte. `fetch -update-lock` re-pins after deliberately changing a source URL.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// gapminderCommit pins the Gapminder Systema Globalis release the tables are built from.
const gapminderCommit = "ee190605fdec9d1c35c38e18e869a400a5818fe6"

func gapminderURL(indicator string) string {
	return "https://raw.githubusercontent.com/open-numbers/ddf--gapminder--systema_globalis/" +
		gapminderCommit + "/countries-etc-datapoints/ddf--datapoints--" + indicator + "--by--geo--time.csv"
}

// rawFile is one downloaded source file.
type rawFile struct {
	Name string // file name in the cache
	URL  string
}

var rawFiles = []rawFile{
	{"wpp2024_medium.csv.gz", "https://population.un.org/wpp/assets/Excel%20Files/1_Indicator%20(Standard)/CSV_FILES/WPP2024_Demographic_Indicators_Medium.csv.gz"},
	{"gm_population.csv", gapminderURL("total_population_with_projections")},
	{"gm_birth_rate.csv", gapminderURL("crude_birth_rate_births_per_1000_population")},
	{"gm_income.csv", gapminderURL("income_per_person_long_series")},
	{"gm_gini.csv", gapminderURL("inequality_index_gini")},
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	cache := fs.String("cache", "worlddata/.cache", "directory of the downloaded raw files")
	lock := fs.String("lock", "worlddata/sources.lock", "SHA-256 pins of the raw files")
	out := fs.String("out", "../content/world", "content/world directory (reads world.yml, writes the tables)")
	life := fs.String("life", "../content/life.yml", "Life settings used to validate nominal income anchors")
	update := fs.Bool("update-lock", false, "fetch: re-pin the downloaded files instead of verifying them")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "fetch":
		err = fetch(*cache, *lock, *update)
	case "build":
		err = build(*cache, *out, *life)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "worlddata:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: worlddata fetch|build [-cache dir] [-lock file] [-out dir] [-life file] [-update-lock]")
	os.Exit(2)
}

func fetch(cache, lockPath string, update bool) error {
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return err
	}
	pins, err := readLock(lockPath)
	if err != nil && !update {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	for _, f := range rawFiles {
		path := filepath.Join(cache, f.Name)
		if _, err := os.Stat(path); err != nil {
			if err := download(client, f.URL, path); err != nil {
				return fmt.Errorf("%s: %w", f.Name, err)
			}
		}
		sum, err := fileSum(path)
		if err != nil {
			return err
		}
		switch {
		case update:
			pins[f.Name] = sum
		case pins[f.Name] != sum:
			return fmt.Errorf("%s: SHA-256 %s does not match the pin %s in %s", f.Name, sum, pins[f.Name], lockPath)
		}
		fmt.Printf("ok %s %s\n", f.Name, sum[:12])
	}
	if update {
		return writeLock(lockPath, pins)
	}
	return nil
}

func download(c *http.Client, url, path string) error {
	resp, err := c.Get(url) //nolint:noctx // one-shot CLI download
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	tmp := path + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, resp.Body); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func fileSum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func readLock(path string) (map[string]string, error) {
	pins := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return pins, fmt.Errorf("%s is missing (run fetch -update-lock once)", path)
		}
		return pins, err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if sum, name, ok := strings.Cut(strings.TrimSpace(sc.Text()), "  "); ok {
			pins[name] = sum
		}
	}
	return pins, sc.Err()
}

func writeLock(path string, pins map[string]string) error {
	names := make([]string, 0, len(pins))
	for n := range pins {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "%s  %s\n", pins[n], n)
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}
