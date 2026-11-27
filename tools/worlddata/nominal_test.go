package main_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

func TestNominalIncomeWorldData(t *testing.T) {
	t.Run("Qing1898", func(t *testing.T) {
		bundle, err := content.Load(os.DirFS("../../content"))
		if err != nil {
			t.Fatal(err)
		}
		year := bundle.World.Territory("china").At(1898)
		taels := 218.22 * year.NominalIndex * bundle.Life.NominalUnits2010["china"]
		// Qing laborer wage magnitudes are documented in docs/data-sources.md.
		if year.Currency.ID != "cn_tael" || !(taels >= 10 && taels <= 150) {
			t.Fatalf("a 218.22 real-dollar net worth in 1898: got %g %s, want tens of taels", taels, year.Currency.ID)
		}
		t.Logf("218.22 real dollars display as %.2f taels", taels)
	})
}

func TestNominalIncomeAnchorGuard(t *testing.T) {
	pins := strings.Fields(string(readFile(t, "sources.lock")))
	for i := 1; i < len(pins); i += 2 {
		if _, err := os.Stat(filepath.Join(".cache", pins[i])); errors.Is(err, os.ErrNotExist) {
			t.Skip("pinned raw sources are unavailable in this checkout")
		} else if err != nil {
			t.Fatal(err)
		}
	}

	var life struct {
		Units map[string]float64 `yaml:"nominal_units_2010"`
	}
	if err := yaml.Unmarshal(readFile(t, "../../content/life.yml"), &life); err != nil {
		t.Fatal(err)
	}
	chinaUnits := life.Units["china"]
	for _, test := range []struct {
		name   string
		factor float64
	}{
		{name: "TooHigh", factor: 3},
		{name: "TooLow", factor: 1.0 / 3},
	} {
		t.Run(test.name, func(t *testing.T) {
			out := t.TempDir()
			if err := os.WriteFile(filepath.Join(out, "world.yml"), readFile(t, filepath.Join(worldDir, "world.yml")), 0o644); err != nil {
				t.Fatal(err)
			}
			life.Units["china"] = chinaUnits * test.factor
			raw, err := yaml.Marshal(life)
			if err != nil {
				t.Fatal(err)
			}
			lifePath := filepath.Join(out, "life.yml")
			if err := os.WriteFile(lifePath, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "go", "run", "./worlddata", "build", "-out", out, "-life", lifePath)
			cmd.Dir = ".."
			output, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(output), "china 1898 cn_tael: nominal median") {
				t.Fatalf("expected a nominal income anchor error, got %v\n%s", err, output)
			}
			files, err := os.ReadDir(out)
			if err != nil {
				t.Fatal(err)
			}
			if len(files) != 2 {
				t.Fatalf("anchor drift wrote partial output: %v", files)
			}
		})
	}
}
