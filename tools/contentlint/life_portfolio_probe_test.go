// Loại đầu vào: danh mục Asset, danh mục Business sáng và tối, danh mục chi tiêu sáng và tối theo thời kỳ, danh mục Hobby, các Habit thuốc lá rượu thuốc phiện và cờ bạc, thẻ mất tài sản do cải cách ruộng đất tập thể hóa quốc hữu hóa cải tạo công thương và các khủng hoảng 1929 1997 2008, hiệu năng đầu vào lớn

package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

const portfolioContent = "../../content"

var portfolioKeys = map[string][]string{
	"Asset":    {"asset", "assets", "asset_catalog", "asset_catalogue"},
	"Business": {"business", "businesses", "business_catalog", "business_catalogue"},
	"Spend":    {"spend", "spends", "spending", "spend_options", "spending_options", "spending_catalog", "spending_catalogue"},
	"Hobby":    {"hobby", "hobbies", "hobby_catalog", "hobby_catalogue"},
	"Habit":    {"habit", "habits", "habit_catalog", "habit_catalogue"},
}

type portfolioRow struct {
	path string
	id   string
	data *yaml.Node
}

func TestLifePortfolioCatalogues(t *testing.T) {
	catalogues := readPortfolioCatalogues(t)
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(portfolioContent)); err != nil {
		t.Fatal(err)
	}
	if err := Lint(dir, io.Discard); err != nil {
		t.Fatalf("the shipped content must pass contentlint: %v", err)
	}

	for _, kind := range []string{"Asset", "Business", "Spend", "Hobby", "Habit"} {
		t.Run(kind, func(t *testing.T) {
			rows := catalogues[kind]
			if len(rows) == 0 {
				t.Fatalf("no authored %s definitions found in the mortal content catalogues", kind)
			}
			if kind == "Business" {
				t.Run("bright and dark Business kinds", func(t *testing.T) {
					if len(rows) < 20 || len(rows) > 30 {
						t.Errorf("got %d Business kinds, want 20–30", len(rows))
					}
					checkPortfolioSides(t, rows)
				})
			}
			if kind == "Spend" {
				for _, period := range portfolioPeriods(t) {
					t.Run(period, func(t *testing.T) {
						from, to, _ := strings.Cut(period, "-")
						start, _ := strconv.Atoi(from)
						end, _ := strconv.Atoi(to)
						var candidates []portfolioRow
						for _, row := range rows {
							if portfolioOverlaps(row, start, end) {
								candidates = append(candidates, row)
							}
						}
						checkPortfolioSides(t, candidates)
					})
				}
			}
			if kind == "Habit" {
				for _, habit := range []struct{ name, terms string }{
					{"tobacco", `tobacco|smok|cigarette|thuốc lá|thuốc lào`},
					{"alcohol", `alcohol|drinking|rượu|bia`},
					{"opium", `opium|thuốc phiện|nha phiến`},
					{"gambling", `gambl|cờ bạc|đánh bạc`},
				} {
					t.Run(habit.name, func(t *testing.T) {
						match := regexp.MustCompile(habit.terms)
						if !slices.ContainsFunc(rows, func(row portfolioRow) bool {
							name := portfolioValue(row.data, "name", "title", "label")
							return match.MatchString(strings.ToLower(row.id + " " + name))
						}) {
							t.Errorf("no %s Habit in the catalogue", habit.name)
						}
					})
				}
			}

			t.Run("malformed authored record", func(t *testing.T) {
				path, original, malformed := corruptPortfolioRow(t, dir, rows[0])
				writePortfolioFile(t, path, malformed)
				t.Cleanup(func() { writePortfolioFile(t, path, original) })
				var report bytes.Buffer
				if err := Lint(dir, &report); err == nil {
					t.Errorf("contentlint accepted a sequence of prices in place of %s %q", kind, rows[0].id)
				}
			})
		})
	}

	t.Run("Perf large content catalogue", func(t *testing.T) {
		assets := catalogues["Asset"]
		if len(assets) == 0 {
			t.Skip("requires an authored Asset record for the malformed input")
		}
		// Both paths traverse the same large, valid card corpus. Only one
		// Asset record changes, and fixture writing stays outside the timer.
		var cards strings.Builder
		for i := range 10_000 {
			fmt.Fprintf(&cards, `- id: portfolio_perf_%05d
  status: draft
  title: Phiên chợ sớm
  text: Bạn đem một rổ rau ra chợ.
  when: age >= 18 && age <= 70
  weight: 1
  once: true
  outcomes:
    - weight: 1
      text: Khách mua hết rau trước giữa trưa.
      effects: {happiness: 1}
`, i)
		}
		writePortfolioFile(t, filepath.Join(dir, "events", "portfolio_perf.yml"), []byte(cards.String()))
		path, original, malformed := corruptPortfolioRow(t, dir, assets[0])
		t.Cleanup(func() { writePortfolioFile(t, path, original) })
		measure := func(data []byte, reject bool) time.Duration {
			t.Helper()
			writePortfolioFile(t, path, data)
			start := time.Now()
			err := Lint(dir, io.Discard)
			elapsed := time.Since(start)
			if (err != nil) != reject {
				t.Fatalf("lint with malformed Asset=%t returned %v", reject, err)
			}
			return elapsed
		}
		control, changed := measure(original, false), measure(malformed, true)
		changed = min(changed, measure(malformed, true))
		control = min(control, measure(original, false))
		if changed > 3*control {
			t.Errorf("linting the %d-byte fixture with a malformed Asset took %v, control %v (limit 3×)", cards.Len(), changed, control)
		}
	})
}

func readPortfolioCatalogues(t *testing.T) map[string][]portfolioRow {
	t.Helper()
	found := make(map[string][]portfolioRow)
	root := os.DirFS(portfolioContent)
	err := fs.WalkDir(root, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch path {
			case "afterlife", "briefs", "events", "moments", "names", "reviews", "schema", "world":
				return fs.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".yml" && ext != ".yaml" {
			return nil
		}
		raw, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if len(doc.Content) == 0 {
			return nil
		}
		for kind, keys := range portfolioKeys {
			base := strings.TrimSuffix(filepath.Base(path), ext)
			addPortfolioRows(found, kind, path, doc.Content[0], keys, slices.Contains(keys, base))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func addPortfolioRows(found map[string][]portfolioRow, kind, path string, node *yaml.Node, keys []string, named bool) {
	if named {
		switch node.Kind {
		case yaml.SequenceNode:
			for _, row := range node.Content {
				if id := portfolioValue(row, "id"); id != "" {
					found[kind] = append(found[kind], portfolioRow{path, id, row})
				}
			}
		case yaml.MappingNode:
			for i := 0; i < len(node.Content); i += 2 {
				key, row := node.Content[i].Value, node.Content[i+1]
				if row.Kind == yaml.MappingNode && !slices.Contains(keys, key) &&
					portfolioValue(row, "id", "name", "title", "label") != "" {
					found[kind] = append(found[kind], portfolioRow{path, key, row})
				}
			}
		}
	}
	if node.Kind == yaml.MappingNode {
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i].Value
			addPortfolioRows(found, kind, path, node.Content[i+1], keys, slices.Contains(keys, key))
		}
	}
}

func portfolioValue(row *yaml.Node, names ...string) string {
	if row.Kind == yaml.MappingNode {
		for _, name := range names {
			for i := 0; i < len(row.Content); i += 2 {
				key, value := row.Content[i].Value, row.Content[i+1]
				if value.Kind == yaml.ScalarNode && key == name {
					return value.Value
				}
			}
		}
	}
	return ""
}

func corruptPortfolioRow(t *testing.T, dir string, row portfolioRow) (string, []byte, []byte) {
	t.Helper()
	path := filepath.Join(dir, row.path)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var replace func(*yaml.Node) bool
	replace = func(node *yaml.Node) bool {
		if node.Kind == yaml.MappingNode && node.Line == row.data.Line && node.Column == row.data.Column {
			*node = yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle, Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Tag: "!!float", Value: "1.25"},
				{Kind: yaml.ScalarNode, Tag: "!!float", Value: "2.5"},
			}}
			return true
		}
		return slices.ContainsFunc(node.Content, replace)
	}
	if !replace(&doc) {
		t.Fatalf("could not locate %q in %s", row.id, row.path)
	}
	malformed, err := yaml.Marshal(&doc)
	if err != nil {
		t.Fatal(err)
	}
	return path, raw, malformed
}

func writePortfolioFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func checkPortfolioSides(t *testing.T, rows []portfolioRow) {
	t.Helper()
	bright, dark := 0, 0
	for _, row := range rows {
		side := strings.ToLower(portfolioValue(row.data, "side", "alignment", "morality", "tone", "kind", "path", "category"))
		if side == "dark" || side == "illegal" || portfolioValue(row.data, "dark", "is_dark", "illegal") == "true" ||
			portfolioValue(row.data, "legal", "bright") == "false" {
			dark++
		} else {
			bright++
		}
	}
	if bright == 0 || dark == 0 {
		t.Errorf("need candidates on both sides, found %d bright and %d dark", bright, dark)
	}
}

func portfolioPeriods(t *testing.T) []string {
	t.Helper()
	files, err := os.ReadDir(filepath.Join(portfolioContent, "briefs", "vietnam_north"))
	if err != nil {
		t.Fatal(err)
	}
	var periods []string
	for _, file := range files {
		if name := file.Name(); portfolioPeriod.MatchString(name) {
			periods = append(periods, strings.TrimSuffix(name, ".yml"))
		}
	}
	if len(periods) == 0 {
		t.Fatal("no known content periods")
	}
	return periods
}

var (
	portfolioPeriod = regexp.MustCompile(`^\d{4}-\d{4}\.yml$`)
	portfolioYear   = regexp.MustCompile(`^\s*\(?\s*year\s*(==|>=|<=|>|<)\s*(\d{4})\s*\)?\s*$`)
)

// Project simple conjunctive year gates onto the period. Eligibility that
// depends on the Life's other circumstances is tested only as a candidate.
func portfolioOverlaps(row portfolioRow, from, to int) bool {
	when := strings.TrimSpace(portfolioValue(row.data, "when"))
	if when == "false" {
		return false
	}
	if strings.Contains(when, "||") {
		return true
	}
	for _, clause := range strings.Split(when, "&&") {
		match := portfolioYear.FindStringSubmatch(clause)
		if match == nil {
			continue
		}
		year, _ := strconv.Atoi(match[2])
		switch match[1] {
		case "==":
			from, to = max(from, year), min(to, year)
		case ">=":
			from = max(from, year)
		case ">":
			from = max(from, year+1)
		case "<=":
			to = min(to, year)
		case "<":
			to = min(to, year-1)
		}
	}
	return from <= to
}

func TestLifePortfolioHistoricalLossCards(t *testing.T) {
	root := os.DirFS(portfolioContent)
	var cards []portfolioRow
	err := fs.WalkDir(root, "events", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || filepath.Ext(path) != ".yml" && filepath.Ext(path) != ".yaml" {
			return nil
		}
		data, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.SequenceNode {
			return nil
		}
		for _, row := range doc.Content[0].Content {
			if id := portfolioValue(row, "id"); id != "" && portfolioHasLoss(row, "") {
				cards = append(cards, portfolioRow{path, id, row})
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, history := range []struct {
		name, terms, place string
		from, to           int
	}{
		{"North Vietnam land reform in 1955", `land.reform|cải cách ruộng đất`, "vietnam_north", 1955, 1955},
		{"collectivisation", `collectivi[sz]|tập thể hóa|vào hợp tác xã`, "", 1850, 2075},
		{"nationalisation", `nationali[sz]|quốc hữu hóa`, "", 1850, 2075},
		{"socialist transformation in 1975–78", `socialist.transform|cải tạo công thương|cải tạo xã hội chủ nghĩa`, "", 1975, 1978},
		{"1929 crisis", `depression|crash|crisis|khủng hoảng|sụp đổ|mất giá`, "", 1929, 1929},
		{"1997 crisis", `asian.financial|crash|crisis|khủng hoảng|sụp đổ|mất giá`, "", 1997, 1997},
		{"2008 crisis", `great.recession|crash|crisis|khủng hoảng|sụp đổ|mất giá`, "", 2008, 2008},
	} {
		t.Run(history.name, func(t *testing.T) {
			theme := regexp.MustCompile(history.terms)
			for _, row := range cards {
				caption := strings.ToLower(row.id + " " + portfolioValue(row.data, "title") +
					" " + portfolioValue(row.data, "text"))
				if !theme.MatchString(caption) || !portfolioOverlaps(row, history.from, history.to) {
					continue
				}
				brief, when := portfolioValue(row.data, "brief"), portfolioValue(row.data, "when")
				if history.place != "" && !portfolioNorthVietnam(brief, when) {
					continue
				}
				// A one-year crisis requires positive date evidence. A
				// generic bankruptcy card cannot stand in for a crisis.
				if history.from == history.to && history.place == "" &&
					!strings.Contains(row.path+" "+when+" "+caption, strconv.Itoa(history.from)) &&
					portfolioOverlaps(row, history.from-5, history.from-5) &&
					portfolioOverlaps(row, history.to+5, history.to+5) {
					continue
				}
				return
			}
			t.Error("no matching historical card with an authored Asset or Business loss")
		})
	}
}

func portfolioNorthVietnam(brief, when string) bool {
	if brief != "" {
		territory, _, _ := strings.Cut(brief, "/")
		return territory == "vietnam_north"
	}
	return strings.Contains(when, `"vietnam_north"`) ||
		strings.Contains(when, `"drv"`) && !strings.Contains(when, `"vietnam_north_central"`)
}

var (
	portfolioHolding = regexp.MustCompile(`asset|business|holding|investment|property|land|field|farm|factory|stock`)
	portfolioLoss    = regexp.MustCompile(`loss|lose|lost|remov|seiz|confiscat|forfeit|repossess|wipe|write.off|nationali[sz]|expropriat`)
)

// Look for a change to a holding in the card data. Titles and narrative
// alone cannot establish that the event changes ownership.
func portfolioHasLoss(node *yaml.Node, path string) bool {
	switch node.Kind {
	case yaml.MappingNode:
		for i := 0; i < len(node.Content); i += 2 {
			key, value := node.Content[i].Value, node.Content[i+1]
			switch key {
			case "id", "title", "text", "label", "when", "why", "brief":
				continue
			}
			if portfolioHasLoss(value, path+" "+key) {
				return true
			}
		}
	case yaml.SequenceNode:
		for _, item := range node.Content {
			if portfolioHasLoss(item, path) {
				return true
			}
		}
	case yaml.ScalarNode:
		terms := strings.ToLower(path + " " + node.Value)
		return portfolioHolding.MatchString(terms) && portfolioLoss.MatchString(terms)
	}
	return false
}
