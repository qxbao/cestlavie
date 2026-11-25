// Loại đầu vào: tài liệu nguồn dữ liệu (docs/data-sources.md), bảng dữ liệu Territory–year thật trong content/, thư mục fixture hỏng cho contentlint
//
// Black-box probe for phase 2 (world data). It only observes public outputs whose shape the
// task fixes: the committed docs/data-sources.md, the committed content/ tree as seen by the
// contentlint command, and the contentlint bad fixtures. It does not assume any file format,
// field name or engine signature.
package worlddataprobe_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const root = "../.."

// buildLint compiles the contentlint command once into a temp dir (public entry point).
func buildLint(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "contentlint")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./contentlint")
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build contentlint: %v\n%s", err, out)
	}
	return bin
}

func lint(bin, dir string) (string, error) {
	out, err := exec.Command(bin, dir).CombinedOutput()
	return string(out), err
}

func TestWorldDataProbe(t *testing.T) {
	t.Run("tài liệu nguồn dữ liệu", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "docs", "data-sources.md"))
		if err != nil {
			t.Fatalf("docs/data-sources.md must exist: %v", err)
		}
		doc := strings.ToLower(string(raw))
		if !regexp.MustCompile(`wpp|world population prospects`).MatchString(doc) {
			t.Errorf("data-sources.md must list UN World Population Prospects (WPP 2024 baseline for 2025–2075)")
		}
		if !strings.Contains(doc, "2024") {
			t.Errorf("data-sources.md must name the WPP 2024 revision")
		}
		if !strings.Contains(doc, "licen") {
			t.Errorf("data-sources.md must state the license of each source")
		}
		if !strings.Contains(doc, "attribution") && !strings.Contains(doc, "cc by") && !strings.Contains(doc, "cc-by") {
			t.Errorf("data-sources.md must give attribution for its sources")
		}
	})

	bin := buildLint(t)

	t.Run("bảng dữ liệu Territory–year thật trong content", func(t *testing.T) {
		contentDir := filepath.Join(root, "content")
		if out, err := lint(bin, contentDir); err != nil {
			t.Fatalf("committed content must pass contentlint: %v\n%s", err, out)
		}
		var all strings.Builder
		err := filepath.WalkDir(contentDir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "schema" {
					return filepath.SkipDir
				}
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			all.Write(b)
			all.WriteByte('\n')
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		text := all.String()
		// The tables must span the whole range, both ends included.
		for _, y := range []string{"1850", "1900", "1954", "1975", "2000", "2025", "2075"} {
			if !strings.Contains(text, y) {
				t.Errorf("content/ data does not mention year %s; tables must cover 1850–2075", y)
			}
		}
	})

	t.Run("thư mục fixture hỏng cho contentlint", func(t *testing.T) {
		// Phase 1 shipped 2 bad fixtures; phase 2 adds one each for a missing Territory–year,
		// a Polity gap/overlap and shares not summing to 1.
		entries, err := os.ReadDir(filepath.Join("..", "contentlint", "testdata"))
		if err != nil {
			t.Fatal(err)
		}
		failing := 0
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, err := lint(bin, filepath.Join("..", "contentlint", "testdata", e.Name())); err != nil {
				failing++
			}
		}
		if failing < 5 {
			t.Fatalf("contentlint must reject at least 5 bad fixtures (2 from phase 1 + missing Territory–year, Polity gap/overlap, shares ≠ 1); got %d", failing)
		}
	})
}
