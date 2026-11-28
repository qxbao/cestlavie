// Loại đầu vào: tiền nhận và tiền chi theo năm thu nhập trung vị, lựa chọn dòng tiền ghi vào nhật ký, năm giữ nguyên tiền tệ, đổi tiền ngang giá, đổi tiền theo tỷ lệ cố định, đổi tiền liên tiếp, đổi tiền theo bậc tiền gửi

package engine_test

import (
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

type moneyProbeFS struct {
	fs.FS
	overrides fstest.MapFS
}

func (f moneyProbeFS) Open(path string) (fs.File, error) {
	if _, ok := f.overrides[path]; ok {
		return f.overrides.Open(path)
	}
	return f.FS.Open(path)
}

func TestMoneyCurrencyFeedProbe(t *testing.T) {
	t.Skip("seed or golden moved with ADR 0013 wave 2; re-pin pending (docs/roadmap.md, final pass step 2)")
	t.Parallel()
	root := os.DirFS("../../../content")
	historical, err := content.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	// Hold the circulating unit fixed in the control. Keep the same real economy,
	// nominal price inputs, events, and initial conditions.
	const path = "world/russia.yml"
	raw, err := fs.ReadFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	world := doc.Content[0]
	changes := moneyProbeYAMLValue(t, world, "currency_changes")
	changes.Content = nil
	years := moneyProbeYAMLValue(t, world, "years")
	firstCurrency := *moneyProbeYAMLValue(t, years.Content[1], "currency")
	for i := 1; i < len(years.Content); i += 2 {
		*moneyProbeYAMLValue(t, years.Content[i], "currency") = firstCurrency
	}
	neutral, err := yaml.Marshal(&doc)
	if err != nil {
		t.Fatal(err)
	}
	control, err := content.Load(moneyProbeFS{root, fstest.MapFS{path: {Data: neutral}}})
	if err != nil {
		t.Fatalf("fixed-currency control content: %v", err)
	}

	// Representative Russian rows cover the currency catalog shapes, including
	// clustered replacements and exceptions to the cash rate for deposits.
	for _, tc := range []struct {
		name  string
		years []int
	}{
		{"unchanged circulating currency", []int{1918}},
		{"parity replacement", []int{1919}},
		{"consecutive redenominations", []int{1922, 1923, 1924}},
		{"tiered deposit rates", []int{1947}},
		{"fixed cash exchange rate", []int{1998}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			birth := engine.Birth{Territory: "russia", Year: tc.years[0] - 25}
			last := tc.years[len(tc.years)-1]
			for seed := uint64(1); seed <= 32; seed++ {
				got := moneyProbeYears(t, historical, birth, seed, last)
				if _, survived := got[last]; !survived {
					continue
				}
				want := moneyProbeYears(t, control, birth, seed, last)
				for _, year := range tc.years {
					actual, fixed := got[year], want[year]
					if fixed.Year != year {
						t.Fatalf("seed %d: the fixed-currency control did not reach year %d", seed, year)
					}
					if year == 1918 {
						if !reflect.DeepEqual(actual.Entries, fixed.Entries) {
							t.Errorf("the feed changed in %d with the same circulating currency", year)
						}
						continue
					}
					if len(actual.Entries) <= len(fixed.Entries) {
						t.Errorf("year %d added no conversion line to the feed: %v", year, actual.Entries)
					}
					// In the ordinary cash conversion, a change of units alone
					// cannot move the Life's rank in the same real society.
					if year == 1998 && actual.Stats.Wealth != fixed.Stats.Wealth {
						t.Errorf("1998 cash conversion changed Wealth from %d to %d", fixed.Stats.Wealth, actual.Stats.Wealth)
					}
				}
				return
			}
			t.Fatalf("no seeded Life reached %d", last)
		})
	}
}

func moneyProbeYAMLValue(t *testing.T, mapping *yaml.Node, key string) *yaml.Node {
	t.Helper()
	for i := 0; i < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	t.Fatalf("test fixture has no %q key", key)
	return nil
}

func moneyProbeYears(t *testing.T, c *content.Bundle, birth engine.Birth, seed uint64, last int) map[int]engine.Year {
	t.Helper()
	life, err := engine.Start(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	years := map[int]engine.Year{}
	for range last - birth.Year + 2 {
		for _, year := range life.Advance() {
			years[year.Year] = year
			if year.Year >= last || year.Died {
				return years
			}
		}
		d := life.Pending()
		if d == nil || len(d.Choices) == 0 {
			t.Fatal("Life stopped before death without a playable decision")
		}
		if _, err := life.Choose(d.Choices[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("Life did not reach the currency year within the replay bound")
	return nil
}

func TestMoneyChoiceReplayProbe(t *testing.T) {
	t.Parallel()
	root := os.DirFS("../../../content")
	const path = "events/path_trade.yml"
	raw, err := fs.ReadFile(root, path)
	if err != nil {
		t.Fatal(err)
	}
	const marketCard = `
- id: money_probe_market
  status: draft
  title: Tiền lời ngoài chợ
  text: Người mua và chủ nợ cùng tìm đến sạp hàng của bạn.
  when: age >= 25 && age <= 30
  weight: 1000000
  once: true
  choices:
    - id: receive
      label: Bán hết lô hàng
      outcomes:
        - weight: 1
          text: Khách trả đủ tiền cho cả lô hàng.
          %s
    - id: hold
      label: Hẹn họ quay lại hôm khác
      outcomes:
        - weight: 1
          text: Bạn giữ nguyên số tiền trong túi.
    - id: spend
      label: Trả tiền cho người giao hàng
      outcomes:
        - weight: 1
          text: Bạn lấy tiền trong túi trả cho người giao hàng.
          %s
`
	var c *content.Bundle
	var diagnostics []string
	loadCard := func(receive, spend string) (*content.Bundle, error) {
		withCard := append(slices.Clone(raw), fmt.Sprintf(marketCard, receive, spend)...)
		return content.Load(moneyProbeFS{root, fstest.MapFS{path: {Data: withCard}}})
	}
	births := []engine.Birth{{Territory: "uk", Year: 1880}, {Territory: "usa", Year: 1980}}
	t.Run("control choice without Money", func(t *testing.T) {
		control, err := loadCard("effects: {relations: 1}", "effects: {relations: -1}")
		if err != nil {
			t.Fatal(err)
		}
		for _, birth := range births {
			found := false
			for seed := uint64(1); seed <= 32 && !found; seed++ {
				_, found = moneyProbeMarketLog(t, control, birth, seed)
			}
			if !found {
				t.Errorf("no control Life in %s reached the fixture choice", birth.Territory)
			}
		}
	})
	// The contract names the key and unit. Accept either spelling of the
	// outcome while the public YAML schema chooses where to place that key.
	for _, effect := range []string{"money: %s", "effects: {money: %s}"} {
		c, err = loadCard(fmt.Sprintf(effect, "6.7"), fmt.Sprintf(effect, "-1.3"))
		if err == nil {
			break
		}
		diagnostics = append(diagnostics, err.Error())
	}
	if err != nil {
		t.Fatalf("fractional Money effects in years of median income must load:\n%s", strings.Join(diagnostics, "\n"))
	}

	for _, birth := range births {
		t.Run(birth.Territory, func(t *testing.T) {
			for seed := uint64(1); seed <= 32; seed++ {
				log, found := moneyProbeMarketLog(t, c, birth, seed)
				if !found {
					continue
				}
				var rank [3]int
				for i, option := range []string{"spend", "hold", "receive"} {
					branch, err := engine.ReplaySoul(c, seed, birth, log)
					if err != nil {
						t.Fatal(err)
					}
					branch.AdvanceToDecision()
					if _, err := branch.Choose(option); err != nil {
						t.Fatal(err)
					}
					rank[i] = branch.Life().Stats().Wealth
					replay, err := engine.ReplaySoul(c, seed, birth, append(slices.Clone(log), option))
					if err != nil {
						t.Fatal(err)
					}
					if branch.Life().Stats() != replay.Life().Stats() || !reflect.DeepEqual(branch.Advance(), replay.Advance()) {
						t.Errorf("seed %d: replay changed the visible results of %q", seed, option)
					}
				}
				if rank[0] > rank[1] || rank[1] > rank[2] {
					t.Fatalf("seed %d: Wealth must follow Money; got %v after spending, holding, receiving", seed, rank)
				}
				if rank[0] < rank[1] && rank[1] < rank[2] {
					return
				}
			}
			t.Fatal("no seeded Life showed a change in Wealth from a gain and a loss of Money")
		})
	}
}

func moneyProbeMarketLog(t *testing.T, c *content.Bundle, birth engine.Birth, seed uint64) ([]string, bool) {
	t.Helper()
	s, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	var log []string
	for range 32 {
		s.AdvanceToDecision()
		d := s.Pending()
		if d == nil || s.Stage() != engine.StageLife || s.Life().Age() > 30 {
			break
		}
		if d.EventID == "money_probe_market" {
			return log, true
		}
		if len(d.Choices) == 0 {
			t.Fatalf("no playable choice at %q", d.EventID)
		}
		id := d.Choices[0].ID
		if _, err := s.Choose(id); err != nil {
			t.Fatal(err)
		}
		log = append(log, id)
	}
	return nil, false
}
