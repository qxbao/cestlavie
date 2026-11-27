// Loại đầu vào: hiệu ứng Wealth ở sự kiện tự động, hiệu ứng Wealth ở lựa chọn, hiệu ứng Wealth ở cảnh Afterlife, chỉ số Wealth khi sinh, Imprint và Rebirth Gate, tăng Wealth từ Pursuit, hiệu năng đầu vào lớn

package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestMoneyContentProbe(t *testing.T) {
	const contentDir = "../../content"
	t.Run("shipped Wealth writes", func(t *testing.T) {
		root := os.DirFS(contentDir)
		type effectSlot struct {
			name, key string
			files     func(string) bool
		}
		slots := []effectSlot{
			{"automatic event and choice effects", "effects", func(path string) bool { return strings.HasPrefix(path, "events/") }},
			{"Afterlife scene effects", "effects", func(path string) bool { return strings.HasPrefix(path, "afterlife/") }},
			{"birth stats", "start_stats", func(path string) bool { return path == "life.yml" }},
			{"Imprint and Rebirth Gate", "start", func(path string) bool { return strings.HasPrefix(path, "afterlife/") }},
			{"Pursuit growth", "stats", func(path string) bool { return path == "pursuits.yml" }},
		}
		hits := make([][]string, len(slots))
		err := fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil || entry.IsDir() || filepath.Ext(path) != ".yml" && filepath.Ext(path) != ".yaml" {
				return walkErr
			}
			if !slices.ContainsFunc(slots, func(slot effectSlot) bool { return slot.files(path) }) {
				return nil
			}
			raw, err := fs.ReadFile(root, path)
			if err != nil {
				return err
			}
			dec := yaml.NewDecoder(bytes.NewReader(raw))
			for {
				var doc yaml.Node
				if err := dec.Decode(&doc); err != nil {
					if err == io.EOF {
						return nil
					}
					return fmt.Errorf("%s: %w", path, err)
				}
				for i, slot := range slots {
					if slot.files(path) {
						for _, line := range moneyLegacyEffectLines(&doc, slot.key) {
							hits[i] = append(hits[i], fmt.Sprintf("%s:%d", path, line))
						}
					}
				}
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, slot := range slots {
			t.Run(slot.name, func(t *testing.T) {
				if found := hits[i]; len(found) != 0 {
					t.Errorf("%d legacy Wealth writes remain, first at %s", len(found), found[0])
				}
			})
		}
	})

	t.Run("contentlint", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(contentDir)); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "events", "money_lint_probe.yml")
		write := func(t *testing.T, cards string) {
			t.Helper()
			if err := os.WriteFile(path, []byte(cards), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, tc := range []struct{ name, card string }{
			{"automatic windfall with inline effects", moneyLintCard(1, "effects: {wealth: 7, happiness: 1}")},
			{"choice loss with block effects", `- id: money_lint_choice
  status: draft
  title: Vốn góp
  text: Một người bạn rủ bạn góp vốn mở quán.
  when: age >= 20
  weight: 1
  choices:
    - id: invest
      label: Góp vốn
      outcomes:
        - weight: 1
          text: Quán đóng cửa và bạn mất vốn.
          effects:
            "wealth": -3
            happiness: -2
    - id: pass
      label: Từ chối
      outcomes:
        - weight: 1
          text: Bạn giữ lại khoản tiền dành dụm.
`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				control := strings.ReplaceAll(tc.card, "wealth", "relations")
				write(t, control)
				var report bytes.Buffer
				if err := Lint(dir, &report); err != nil {
					t.Fatalf("control card must pass contentlint: %v\n%s", err, report.String())
				}
				write(t, tc.card)
				report.Reset()
				err := Lint(dir, &report)
				if err == nil || !strings.Contains(strings.ToLower(report.String()), "wealth") {
					t.Errorf("contentlint must diagnose the Wealth effect: %v\n%s", err, report.String())
				}
			})
		}

		t.Run("Perf large event catalog", func(t *testing.T) {
			var base strings.Builder
			for i := range 9000 {
				base.WriteString(moneyLintCard(i, "effects: {happiness: 1}"))
			}
			control := base.String() + moneyLintCard(9000, "effects: {relations: 7}")
			legacy := base.String() + moneyLintCard(9000, "effects: {wealth: 7}")
			measure := func(cards string, reject bool) time.Duration {
				write(t, cards)
				start := time.Now()
				err := Lint(dir, io.Discard)
				elapsed := time.Since(start)
				if (err != nil) != reject {
					if reject {
						t.Fatal("contentlint accepted the legacy effect at the end of the catalog")
					}
					t.Fatalf("control catalog must pass contentlint: %v", err)
				}
				return elapsed
			}
			// Use the faster of two runs on each path to discount incidental machine load.
			controlFirst := measure(control, false)
			legacyFirst := measure(legacy, true)
			legacyTime := min(legacyFirst, measure(legacy, true))
			controlTime := min(controlFirst, measure(control, false))
			if legacyTime > 3*controlTime {
				t.Errorf("linting the %d-byte catalog with a legacy effect took %v, control %v (limit 3x)", len(legacy), legacyTime, controlTime)
			}
		})
	})
}

func moneyLegacyEffectLines(node *yaml.Node, slot string) []int {
	var lines []int
	if node.Kind == yaml.MappingNode {
		for i := 0; i < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			if key.Value == slot && value.Kind == yaml.MappingNode {
				for j := 0; j < len(value.Content); j += 2 {
					if effect := value.Content[j]; effect.Value == "wealth" {
						lines = append(lines, effect.Line)
					}
				}
			}
		}
	}
	for _, child := range node.Content {
		lines = append(lines, moneyLegacyEffectLines(child, slot)...)
	}
	return lines
}

func moneyLintCard(id int, effects string) string {
	return fmt.Sprintf(`- id: money_lint_%05d
  status: draft
  title: Buổi chợ sớm
  text: Bạn mang rau ra chợ bán.
  when: age >= 18 && age <= 70
  weight: 1
  outcomes:
    - weight: 1
      text: Một người quen ghé mua hết rổ rau.
      %s
`, id, effects)
}
