package content

import (
	"fmt"
	"slices"
	"sort"
)

// The material world by era (ADR 0013, decision 5): per Territory, authored anchor years for the share of
// households with electricity, a bank account and each appliance, and the years a stock exchange is open to
// private buyers and the state allocates housing. Anchors are interpolated linearly between years and held flat
// outside them. The file is hand-authored (content/material.yml), not generated: see docs/data-sources.md.

// MaterialYear is one Territory-year of the material world.
type MaterialYear struct {
	ElectricityUrban, ElectricityRural float64 // share of households with mains electricity
	Bank, TV, Fridge, Computer         float64 // share of households with a bank account or the appliance
	Landline, Mobile, Internet         float64
	StockExchange                      bool // a stock exchange open to private buyers
	StateHousing                       bool // the state allocates housing (waiting lists, no private housing market in towns)
}

type materialSeries struct {
	ElectricityUrban [][]float64 `yaml:"electricity_urban"`
	ElectricityRural [][]float64 `yaml:"electricity_rural"`
	Bank             [][]float64 `yaml:"bank"`
	TV               [][]float64 `yaml:"tv"`
	Fridge           [][]float64 `yaml:"fridge"`
	Computer         [][]float64 `yaml:"computer"`
	Landline         [][]float64 `yaml:"landline"`
	Mobile           [][]float64 `yaml:"mobile"`
	Internet         [][]float64 `yaml:"internet"`
}

type materialEntry struct {
	IDs           []string       `yaml:"ids"`
	Source        string         `yaml:"source"`
	Estimated     bool           `yaml:"estimated"`
	Series        materialSeries `yaml:"series"`
	StockExchange [][]int        `yaml:"stock_exchange"` // inclusive [from, to] year ranges
	StateHousing  [][]int        `yaml:"state_housing"`
}

// MaterialRules are the numbers every Territory shares.
type MaterialRules struct {
	// FormalPayBankFactor multiplies the bank-account share of a household whose earner is paid wages outside farming
	// (the employer pays into an account), so formal work opens an account earlier than the national share.
	FormalPayBankFactor float64 `yaml:"formal_pay_bank_factor"`
}

type materialFile struct {
	Rules       MaterialRules   `yaml:"rules"`
	Territories []materialEntry `yaml:"territories"`
}

// MaterialAt returns the material world of a year (clamped to the covered range).
func (t *Territory) MaterialAt(year int) *MaterialYear {
	if len(t.material) == 0 {
		return &MaterialYear{}
	}
	return &t.material[min(max(year-t.from, 0), len(t.material)-1)]
}

func interpolate(points [][]float64, year int) float64 {
	if len(points) == 0 {
		return 0
	}
	y := float64(year)
	if y <= points[0][0] {
		return points[0][1]
	}
	for i := 1; i < len(points); i++ {
		if y <= points[i][0] {
			a, b := points[i-1], points[i]
			return a[1] + (b[1]-a[1])*(y-a[0])/(b[0]-a[0])
		}
	}
	return points[len(points)-1][1]
}

func inRanges(ranges [][]int, year int) bool {
	return slices.ContainsFunc(ranges, func(r []int) bool { return year >= r[0] && year <= r[1] })
}

func (w *World) loadMaterial(files map[string][]byte, add func(file string, err error)) {
	raw, ok := files["material.yml"]
	if !ok {
		return // a bundle without the file (a test fixture) has no material world: nothing exists in any year
	}
	var mf materialFile
	if err := decode(raw, &mf); err != nil {
		add("material.yml", err)
		return
	}
	if mf.Rules.FormalPayBankFactor < 1 {
		add("material.yml", fmt.Errorf("rules.formal_pay_bank_factor %v must be at least 1", mf.Rules.FormalPayBankFactor))
	}
	w.Material = mf.Rules
	seen := map[string]bool{}
	for i, e := range mf.Territories {
		bad := func(format string, args ...any) {
			add("material.yml", fmt.Errorf("entry #%d: %s", i, fmt.Sprintf(format, args...)))
		}
		if _, ok := w.Sources[e.Source]; !ok {
			bad("unknown source %q", e.Source)
		}
		series := map[string][][]float64{
			"electricity_urban": e.Series.ElectricityUrban, "electricity_rural": e.Series.ElectricityRural, "bank": e.Series.Bank,
			"tv": e.Series.TV, "fridge": e.Series.Fridge, "computer": e.Series.Computer, "landline": e.Series.Landline,
			"mobile": e.Series.Mobile, "internet": e.Series.Internet,
		}
		names := make([]string, 0, len(series))
		for name := range series {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			pts := series[name]
			if len(pts) == 0 {
				bad("series %s is empty", name)
			}
			for j, p := range pts {
				if len(p) != 2 || p[1] < 0 || p[1] > 1 || j > 0 && p[0] <= pts[j-1][0] {
					bad("series %s point #%d needs [year, share in 0..1] with years ascending", name, j)
					break
				}
			}
		}
		for _, r := range append(slices.Clone(e.StockExchange), e.StateHousing...) {
			if len(r) != 2 || r[0] > r[1] {
				bad("a year range needs [from, to] with from <= to")
			}
		}
		for _, id := range e.IDs {
			t := w.byID[id]
			if t == nil || seen[id] {
				bad("territory %q is unknown or listed twice", id)
				continue
			}
			seen[id] = true
			t.material = make([]MaterialYear, w.To-w.From+1)
			for k := range t.material {
				year := w.From + k
				t.material[k] = MaterialYear{
					ElectricityUrban: interpolate(e.Series.ElectricityUrban, year), ElectricityRural: interpolate(e.Series.ElectricityRural, year),
					Bank: interpolate(e.Series.Bank, year), TV: interpolate(e.Series.TV, year), Fridge: interpolate(e.Series.Fridge, year),
					Computer: interpolate(e.Series.Computer, year), Landline: interpolate(e.Series.Landline, year),
					Mobile: interpolate(e.Series.Mobile, year), Internet: interpolate(e.Series.Internet, year),
					StockExchange: inRanges(e.StockExchange, year), StateHousing: inRanges(e.StateHousing, year),
				}
			}
		}
	}
	for _, t := range w.Territories {
		if !seen[t.ID] {
			add("material.yml", fmt.Errorf("territory %q has no entry", t.ID))
		}
	}
}
