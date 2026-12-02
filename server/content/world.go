package content

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Faith shares and Birth Standing shares use these fixed category ids (the order is part of
// the deterministic birth draw).
var (
	FaithIDs    = []string{"christian", "muslim", "hindu", "buddhist", "folk", "jewish", "none", "other", "shinto"}
	StandingIDs = []string{"free", "slave", "serf", "caste", "persecuted"}
	// Temperaments are the inborn dispositions of a Life (drawn at birth, or set by a Rebirth Gate option).
	Temperaments = []string{"calm", "curious", "outgoing", "steadfast", "cautious", "impetuous"}
)

const sharesTolerance = 1e-6

// Value is one sourced number of a Territory–year: [value, source id, estimated].
type Value struct {
	V   float64
	Src string
	Est bool
}

// UnmarshalYAML reads the compact `[v, src, est]` form.
func (v *Value) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.SequenceNode || len(n.Content) != 3 {
		return fmt.Errorf("line %d: a value must be [number, source id, estimated]", n.Line)
	}
	if err := n.Content[0].Decode(&v.V); err != nil {
		return fmt.Errorf("line %d: %w", n.Content[0].Line, err)
	}
	if err := n.Content[1].Decode(&v.Src); err != nil {
		return fmt.Errorf("line %d: %w", n.Content[1].Line, err)
	}
	if n.Content[2].Tag != "!!bool" {
		return fmt.Errorf("line %d: estimated flag must be a boolean", n.Content[2].Line)
	}
	if err := n.Content[2].Decode(&v.Est); err != nil {
		return fmt.Errorf("line %d: %w", n.Content[2].Line, err)
	}
	return nil
}

// Shares is a sourced distribution over categories (Faith, Birth Standing).
type Shares struct {
	Src string             `yaml:"s"`
	Est bool               `yaml:"e"`
	V   map[string]float64 `yaml:"v"`
}

type yearRow struct {
	Births            Value         `yaml:"births"`
	MaleBirthShare    Value         `yaml:"male_birth_share"`
	UrbanShare        Value         `yaml:"urban_share"`
	Pop               Value         `yaml:"pop"`
	U5                Value         `yaml:"u5"`
	Adult             Value         `yaml:"adult"`
	Old               Value         `yaml:"old"`
	E0                Value         `yaml:"e0"`
	GDP               Value         `yaml:"gdp"`
	Gini              Value         `yaml:"gini"`
	Faith             Shares        `yaml:"faith"`
	Standing          Shares        `yaml:"standing"`
	Currency          currencyRow   `yaml:"currency"`
	PriceLevel        Value         `yaml:"price_level"`
	Sectors           employmentRow `yaml:"sectors"`
	CauseMix          Shares        `yaml:"cause_mix"`
	MaternalMortality Value         `yaml:"maternal_mortality"`
}

type dataFile struct {
	Territory       string              `yaml:"territory"`
	Years           map[int]yearRow     `yaml:"years"`
	CurrencyChanges []currencyChangeRow `yaml:"currency_changes"`
}

// PolitySourceID identifies the authored Polity timelines in world/world.yml.
const PolitySourceID = "polity_timeline"

// Source describes the provenance of a World value.
type Source struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	License     string `yaml:"license"`
	URL         string `yaml:"url"`
	Attribution string `yaml:"attribution"`
}

// Polity is a state governing a Territory over an inclusive span of years.
type Polity struct {
	ID     string `yaml:"id"`
	Name   string `yaml:"name"`
	NameVI string `yaml:"name_vi"`
	From   int    `yaml:"from"`
	To     int    `yaml:"to"`
}

// EraName is the Vietnamese display name a Territory takes from a year on.
type EraName struct {
	From   int    `yaml:"from"`
	NameVI string `yaml:"name_vi"`
}

type worldFile struct {
	From        int       `yaml:"from"`
	To          int       `yaml:"to"`
	LastBirth   int       `yaml:"last_birth"`
	Countries   []Country `yaml:"countries"`
	Territories []struct {
		ID       string    `yaml:"id"`
		Country  string    `yaml:"country"`
		Name     string    `yaml:"name"`
		NameVI   string    `yaml:"name_vi"`
		EraNames []EraName `yaml:"era_names"` // later names, in year order
		// Qualify adds the Country's name after the Territory's ("Nam Kỳ (Việt Nam)") wherever it is shown.
		Qualify  bool     `yaml:"qualify"`
		Polities []Polity `yaml:"polities"`
		// DefaultFaith is what "no religion" at birth means in this Territory.
		DefaultFaith string `yaml:"default_faith"`
		// Branches splits a Faith into denominations: the share of each branch among the Territory's
		// followers of that Faith (a Faith not listed has no branches). Shares sum to 1.
		Branches map[string]map[string]float64 `yaml:"branches"`
	} `yaml:"territories"`
}

// TerritoryYear is the data of one Territory in one year.
type TerritoryYear struct {
	Births, Pop       float64
	MaleBirthShare    float64
	UrbanShare        float64
	E0                float64 // life expectancy at birth, as published (the model is checked against it)
	GDP               float64 // GDP per capita, PPP, international dollars
	Gini              float64 // 0–1
	Mortality         Mortality
	Faith             []float64 // by FaithIDs
	Standing          []float64 // by StandingIDs
	Currency          Currency
	PriceLevel        Value   // continuous Territory price index, 2010 = 100
	NominalIndex      float64 // period cash units per 2010 unit, adjusted for price level
	CurrencyChange    *CurrencyChange
	Sectors           EmploymentShares
	CauseMix          []float64 // by DeathCauseIDs
	MaternalMortality float64   // risk per live birth
	FactSources       FactSources
}

// FactSources retains attribution for the values exposed in the Territory-year panel.
type FactSources struct {
	Population, LifeExpectancy, GDPPerCapita, UrbanShare, Gini, Faith string
}

// Territory is a stable geographic area (modern borders) with its Polities and yearly data.
type Territory struct {
	ID, Name string
	Country  string    // id of the Country the Territory belongs to
	nameVI   string    // Vietnamese name before the first era name
	eraNames []EraName // later Vietnamese names, in year order
	// qualifier is the Country's name added after a region's name ("Nam Kỳ (Việt Nam)"), for a Territory that is a
	// part of its Country whose name alone does not say where it is; empty otherwise.
	qualifier string
	// DefaultFaith is what a Life recorded as "no religion" is judged as (the Territory's folk or cultural religion).
	DefaultFaith    string
	Polities        []Polity
	CurrencyChanges []CurrencyChange // in year order
	from            int
	years           []TerritoryYear
	material        []MaterialYear           // the material world by year (material.yml)
	branches        map[string][]branchShare // by Faith, branches in id order
}

type branchShare struct {
	id    string
	share float64
}

// BranchAt picks the branch of faith by a uniform number in [0,1): the denomination a follower of that Faith
// is born into in this Territory ("" if the Faith has no branches here).
func (t *Territory) BranchAt(faith string, u float64) string {
	bs := t.branches[faith]
	for _, b := range bs {
		if u < b.share {
			return b.id
		}
		u -= b.share
	}
	if len(bs) > 0 {
		return bs[len(bs)-1].id
	}
	return ""
}

// MainBranch is the largest branch of faith in this Territory: what a Conversion to the Faith joins ("" if none).
func (t *Territory) MainBranch(faith string) string {
	best := ""
	var top float64
	for _, b := range t.branches[faith] {
		if b.share > top {
			best, top = b.id, b.share
		}
	}
	return best
}

// At returns the data of a year, clamped to the covered range.
func (t *Territory) At(year int) *TerritoryYear {
	i := min(max(year-t.from, 0), len(t.years)-1)
	return &t.years[i]
}

// PolityAt returns the Polity governing the Territory in a year (clamped to the covered range).
func (t *Territory) PolityAt(year int) *Polity {
	year = min(max(year, t.Polities[0].From), t.Polities[len(t.Polities)-1].To)
	for i := range t.Polities {
		if year <= t.Polities[i].To {
			return &t.Polities[i]
		}
	}
	return &t.Polities[len(t.Polities)-1]
}

// NameAt returns the Territory's Vietnamese display name in a year.
func (t *Territory) NameAt(year int) string {
	name := t.nameVI
	for _, e := range t.eraNames {
		if year < e.From {
			break
		}
		name = e.NameVI
	}
	if t.qualifier != "" {
		return name + " (" + t.qualifier + ")"
	}
	return name
}

// World is the Territory–year data of the game. To is the last timeline year, when the End of the Three
// Worlds comes; LastBirth is the latest year a new Life may be born in by choice or by a random draw
// (the present, ADR 0026). A Life born into its lineage keeps its own year up to To.
type World struct {
	From, To    int
	LastBirth   int
	Countries   []Country    // in world.yml order
	Territories []*Territory // in world.yml order
	Sources     map[string]Source
	Material    MaterialRules // from material.yml
	byID        map[string]*Territory
}

// Country is what a player picks as a birthplace: one or more Territories.
type Country struct {
	ID     string `yaml:"id"`
	NameVI string `yaml:"name_vi"`
}

// HasCountry reports whether id is a declared Country.
func (w *World) HasCountry(id string) bool {
	return slices.ContainsFunc(w.Countries, func(c Country) bool { return c.ID == id })
}

// HasPolity reports whether some Territory has the Polity id.
func (w *World) HasPolity(id string) bool {
	for _, t := range w.Territories {
		if slices.ContainsFunc(t.Polities, func(p Polity) bool { return p.ID == id }) {
			return true
		}
	}
	return false
}

// Territory looks a Territory up by id (nil if unknown).
func (w *World) Territory(id string) *Territory { return w.byID[id] }

// loadWorld parses and validates everything under world/. All problems are reported.
// dataCache keeps the decoded territory data files by the hash of their bytes. They are by far the largest
// content files and nothing reads them except buildYears and loadCurrencyChanges, which only read them (the
// Territory keeps copies of the scalars it needs), so every Load of the same bytes in one process (the engine
// tests load the shipped content dozens of times) decodes them once. Failed decodes are never cached.
var dataCache sync.Map // [sha256.Size]byte -> *dataCacheEntry

type dataCacheEntry struct {
	once sync.Once
	df   dataFile
	err  error
}

func decodeDataFile(raw []byte, out *dataFile) error {
	v, _ := dataCache.LoadOrStore(sha256.Sum256(raw), &dataCacheEntry{})
	e := v.(*dataCacheEntry)
	e.once.Do(func() { e.err = decode(raw, &e.df) })
	if e.err != nil {
		return decode(raw, out) // a fresh decode keeps the error text of the failing call
	}
	*out = e.df
	return nil
}

func loadWorld(files map[string][]byte, add func(file string, err error)) *World {
	w := &World{byID: map[string]*Territory{}, Sources: map[string]Source{}}

	var wf worldFile
	if raw, ok := files["world/world.yml"]; !ok {
		add("world/world.yml", errors.New("file missing"))
		return w
	} else if err := decode(raw, &wf); err != nil {
		add("world/world.yml", err)
		return w
	}
	w.From, w.To, w.LastBirth = wf.From, wf.To, wf.LastBirth
	if wf.From > wf.To {
		add("world/world.yml", fmt.Errorf("from %d is after to %d", wf.From, wf.To))
	}
	if wf.LastBirth < wf.From || wf.LastBirth > wf.To {
		add("world/world.yml", fmt.Errorf("last_birth %d must lie within %d–%d", wf.LastBirth, wf.From, wf.To))
		return w
	}

	var sf struct {
		Sources []Source `yaml:"sources"`
	}
	if raw, ok := files["world/sources.yml"]; !ok {
		add("world/sources.yml", errors.New("file missing"))
	} else if err := decode(raw, &sf); err != nil {
		add("world/sources.yml", err)
	}
	for _, s := range sf.Sources {
		if s.ID == "" || s.Name == "" || s.License == "" || s.Attribution == "" {
			add("world/sources.yml", fmt.Errorf("source %q needs id, name, license and attribution", s.ID))
		}
		if _, dup := w.Sources[s.ID]; dup {
			add("world/sources.yml", fmt.Errorf("source %q has a duplicate id", s.ID))
		}
		w.Sources[s.ID] = s
	}

	data := map[string]*dataFile{}
	names := make([]string, 0)
	for name := range files {
		if strings.HasPrefix(name, "world/") && name != "world/world.yml" && name != "world/sources.yml" {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	// The territory files are large and independent: decode them in parallel, then fold the results in order.
	decoded := make([]dataFile, len(names))
	decodeErr := make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			decodeErr[i] = decodeDataFile(files[name], &decoded[i])
		}()
	}
	wg.Wait()
	for i, name := range names {
		df := decoded[i]
		if decodeErr[i] != nil {
			add(name, decodeErr[i])
			continue
		}
		if _, dup := data[df.Territory]; dup {
			add(name, fmt.Errorf("territory %q has more than one data file", df.Territory))
			continue
		}
		data[df.Territory] = &df
	}

	w.Countries = wf.Countries
	for i, c := range wf.Countries {
		if c.ID == "" || c.NameVI == "" || slices.ContainsFunc(wf.Countries[:i], func(o Country) bool { return o.ID == c.ID }) {
			add("world/world.yml", fmt.Errorf("country #%d needs a unique id and name_vi", i))
		}
	}
	declared := map[string]bool{}
	for _, tw := range wf.Territories {
		declared[tw.ID] = true
		if !w.HasCountry(tw.Country) {
			add("world/world.yml", fmt.Errorf("territory %q: country %q is not declared in countries", tw.ID, tw.Country))
		}
		t := &Territory{ID: tw.ID, Country: tw.Country, Name: tw.Name, nameVI: tw.NameVI, eraNames: tw.EraNames, DefaultFaith: tw.DefaultFaith, Polities: tw.Polities, from: wf.From}
		if tw.Qualify {
			for _, c := range wf.Countries {
				if c.ID == tw.Country {
					t.qualifier = c.NameVI
				}
			}
		}
		for i, e := range tw.EraNames {
			if e.NameVI == "" || e.From <= wf.From || e.From > wf.To || i > 0 && e.From <= tw.EraNames[i-1].From {
				add("world/world.yml", fmt.Errorf("territory %q: era name #%d needs name_vi and a year after %d, after the previous era name, up to %d", tw.ID, i, wf.From, wf.To))
			}
		}
		if tw.DefaultFaith == "none" || !slices.Contains(FaithIDs, tw.DefaultFaith) {
			add("world/world.yml", fmt.Errorf("territory %q: default_faith %q must be a Faith other than none", tw.ID, tw.DefaultFaith))
		}
		for faith, shares := range tw.Branches {
			var sum float64
			var bs []branchShare
			for id, share := range shares {
				bs = append(bs, branchShare{id, share})
				sum += share
			}
			sort.Slice(bs, func(i, j int) bool { return bs[i].id < bs[j].id }) // a fixed order: the birth draw is deterministic
			if !slices.Contains(FaithIDs, faith) || math.Abs(sum-1) > sharesTolerance {
				add("world/world.yml", fmt.Errorf("territory %q: branches of %q must belong to a Faith and sum to 1", tw.ID, faith))
			}
			if t.branches == nil {
				t.branches = map[string][]branchShare{}
			}
			t.branches[faith] = bs
		}
		if _, dup := w.byID[tw.ID]; dup {
			add("world/world.yml", fmt.Errorf("territory %q has a duplicate id", tw.ID))
			continue
		}
		w.byID[tw.ID] = t
		w.Territories = append(w.Territories, t)
		checkPolities(t, wf.From, wf.To, func(err error) { add("world/world.yml", err) })
		df, ok := data[tw.ID]
		if !ok {
			add("world", fmt.Errorf("territory %q has no data file", tw.ID))
			continue
		}
		t.years = buildYears(t.ID, df, wf.From, wf.To, w.Sources, func(err error) { add("world/"+tw.ID, err) })
		loadCurrencyChanges(t, df, wf.From, wf.To, w.Sources, func(err error) { add("world/"+tw.ID, err) })
		t.indexNominalCurrency()
	}
	w.loadMaterial(files, add)
	for id := range data {
		if !declared[id] {
			add("world", fmt.Errorf("data for territory %q, which world.yml does not declare", id))
		}
	}
	return w
}

// checkPolities requires the timeline to cover [from,to] with no gap and no overlap.
func checkPolities(t *Territory, from, to int, bad func(error)) {
	if len(t.Polities) == 0 {
		bad(fmt.Errorf("territory %q has no Polity", t.ID))
		return
	}
	ps := t.Polities
	for i, p := range ps {
		if p.ID == "" || p.Name == "" || p.NameVI == "" {
			bad(fmt.Errorf("territory %q: Polity #%d needs id, name and name_vi", t.ID, i))
		}
		if p.From > p.To {
			bad(fmt.Errorf("territory %q: Polity %q starts after it ends", t.ID, p.ID))
		}
		switch {
		case i == 0 && p.From != from:
			bad(fmt.Errorf("territory %q: Polity gap: first Polity %q starts in %d, not %d", t.ID, p.ID, p.From, from))
		case i > 0 && p.From > ps[i-1].To+1:
			bad(fmt.Errorf("territory %q: Polity gap between %q (to %d) and %q (from %d)", t.ID, ps[i-1].ID, ps[i-1].To, p.ID, p.From))
		case i > 0 && p.From <= ps[i-1].To:
			bad(fmt.Errorf("territory %q: Polity overlap between %q (to %d) and %q (from %d)", t.ID, ps[i-1].ID, ps[i-1].To, p.ID, p.From))
		}
	}
	if last := ps[len(ps)-1]; last.To != to {
		bad(fmt.Errorf("territory %q: Polity gap: last Polity %q ends in %d, not %d", t.ID, last.ID, last.To, to))
	}
}

func buildYears(id string, df *dataFile, from, to int, srcs map[string]Source, bad func(error)) []TerritoryYear {
	out := make([]TerritoryYear, to-from+1)
	for y := range df.Years {
		if y < from || y > to {
			bad(fmt.Errorf("territory %q: year %d is outside %d–%d", id, y, from, to))
		}
	}
	for y := from; y <= to; y++ {
		row, ok := df.Years[y]
		if !ok {
			bad(fmt.Errorf("territory %q: missing year %d", id, y))
			continue
		}
		where := fmt.Sprintf("territory %q year %d", id, y)
		check := func(name string, v Value, lo, hi float64) {
			if _, ok := srcs[v.Src]; !ok {
				bad(fmt.Errorf("%s: %s has unknown source %q", where, name, v.Src))
			}
			if math.IsNaN(v.V) || v.V < lo || v.V > hi {
				bad(fmt.Errorf("%s: %s=%v is outside [%v,%v]", where, name, v.V, lo, hi))
			}
		}
		check("births", row.Births, 1, 1e10)
		check("male_birth_share", row.MaleBirthShare, 0.01, 0.99)
		check("urban_share", row.UrbanShare, 0, 1)
		check("pop", row.Pop, 1, 1e11)
		check("u5", row.U5, 0.0001, 0.9)
		check("adult", row.Adult, 0.0001, 0.99)
		check("old", row.Old, 0.05, 20)
		check("e0", row.E0, 5, 100)
		check("gdp", row.GDP, 10, 1e7)
		check("gini", row.Gini, 0, 0.95)
		check("price_level", row.PriceLevel, math.SmallestNonzeroFloat64, math.MaxFloat64)
		check("maternal_mortality", row.MaternalMortality, 0, 1)
		currency := loadCurrency(row.Currency, where, srcs, bad)
		sectors := loadEmployment(row.Sectors, where, srcs, bad)
		faith, ok1 := shares(where, "faith", row.Faith, FaithIDs, srcs, bad)
		standing, ok2 := shares(where, "standing", row.Standing, StandingIDs, srcs, bad)
		causes, ok3 := shares(where, "cause_mix", row.CauseMix, DeathCauseIDs[:], srcs, bad)
		if !ok1 || !ok2 || !ok3 {
			continue
		}
		out[y-from] = TerritoryYear{
			Births: row.Births.V, Pop: row.Pop.V, E0: row.E0.V, GDP: row.GDP.V, Gini: row.Gini.V,
			MaleBirthShare: row.MaleBirthShare.V,
			UrbanShare:     row.UrbanShare.V,
			Mortality:      NewMortality(row.U5.V, row.Adult.V, row.Old.V),
			Faith:          faith, Standing: standing,
			Currency: currency, PriceLevel: row.PriceLevel, Sectors: sectors, CauseMix: causes,
			MaternalMortality: row.MaternalMortality.V,
			FactSources: FactSources{
				Population: row.Pop.Src, LifeExpectancy: row.E0.Src, GDPPerCapita: row.GDP.Src,
				UrbanShare: row.UrbanShare.Src, Gini: row.Gini.Src, Faith: row.Faith.Src,
			},
		}
	}
	return out
}

// shares validates a distribution and returns it as a slice in the order of ids.
func shares(where, name string, s Shares, ids []string, srcs map[string]Source, bad func(error)) ([]float64, bool) {
	ok := true
	if _, found := srcs[s.Src]; !found {
		bad(fmt.Errorf("%s: %s has unknown source %q", where, name, s.Src))
		ok = false
	}
	out := make([]float64, len(ids))
	var sum float64
	for k, v := range s.V {
		i := indexOf(ids, k)
		if i < 0 {
			bad(fmt.Errorf("%s: %s has unknown category %q", where, name, k))
			ok = false
			continue
		}
		if math.IsNaN(v) || v < 0 || v > 1 {
			bad(fmt.Errorf("%s: %s.%s must be a finite share in [0,1]", where, name, k))
			ok = false
		}
		out[i] = v
		sum += v
	}
	if math.Abs(sum-1) > sharesTolerance {
		bad(fmt.Errorf("%s: %s shares sum to %.6g, not 1", where, name, sum))
		ok = false
	}
	return out, ok
}

func indexOf(ids []string, id string) int {
	for i, v := range ids {
		if v == id {
			return i
		}
	}
	return -1
}
