// Loại đầu vào: danh mục tên đủ cho từng Territory, danh mục bị thiếu, tên Trung Quốc có chữ Hán, nguồn SSA và ONS, danh sách 20 tên cũ

package main

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"gopkg.in/yaml.v3"
)

func TestTerritoryNameContent(t *testing.T) {
	const root = "../../content"
	world, err := os.ReadFile(filepath.Join(root, "world", "world.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var registry struct {
		Territories []struct{ ID string } `yaml:"territories"`
	}
	if err := yaml.Unmarshal(world, &registry); err != nil {
		t.Fatal(err)
	}
	for _, territory := range registry.Territories {
		t.Run("catalogue/"+territory.ID, func(t *testing.T) {
			name := filepath.Join(root, "names", territory.ID+".yml")
			raw, err := os.ReadFile(name)
			if err != nil {
				t.Fatalf("missing Territory name catalogue %s: %v", name, err)
			}
			if len(strings.TrimSpace(string(raw))) == 0 {
				t.Fatal("empty Territory name catalogue")
			}
			if territory.ID == "china" && !strings.ContainsFunc(string(raw), func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				t.Error("Chinese catalogue contains no Han characters")
			}
		})
	}

	t.Run("complete name catalogues pass contentlint", func(t *testing.T) {
		if err := Lint(root, io.Discard); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("missing Territory catalogue fails contentlint", func(t *testing.T) {
		// Remove a whole catalogue without substituting an invented YAML schema.
		// CopyFS never writes into the shipped content directory.
		dir, err := os.MkdirTemp(".", "identity-probe-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		})
		if err := os.CopyFS(dir, os.DirFS(root)); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, "names", "russia.yml")); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		var diagnostics strings.Builder
		if err := Lint(dir, &diagnostics); err == nil {
			t.Fatal("contentlint accepted a World with no Russian name catalogue")
		}
		if report := strings.ToLower(diagnostics.String()); !strings.Contains(report, "russia") || !strings.Contains(report, "name") {
			t.Errorf("contentlint did not identify the missing Russian name catalogue: %s", diagnostics.String())
		}
	})

	t.Run("legacy shared Figure name list", func(t *testing.T) {
		raw, err := fs.ReadFile(os.DirFS(root), "life.yml")
		if err != nil {
			t.Fatal(err)
		}
		var cfg struct {
			Figures struct{ Names []string } `yaml:"figures"`
		}
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			t.Fatal(err)
		}
		if len(cfg.Figures.Names) != 0 {
			t.Errorf("life.yml still supplies the shared list of %d Figure names", len(cfg.Figures.Names))
		}
	})
}

func TestBirthNameSourceLicences(t *testing.T) {
	raw, err := os.ReadFile("../../docs/data-sources.md")
	if err != nil {
		t.Fatal(err)
	}
	docs := strings.ToLower(string(raw))
	for _, tc := range []struct {
		name, source, licence string
	}{
		{"US Social Security Administration", `\bssa\b|social security administration`, `public domain`},
		{"England and Wales Office for National Statistics", `\bons\b|office for national statistics`, `\bogl\b|open government licen[cs]e`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !regexp.MustCompile(tc.source).MatchString(docs) || !regexp.MustCompile(tc.licence).MatchString(docs) {
				t.Errorf("data-sources.md lacks the %s name source or its licence", tc.name)
			}
		})
	}
}
