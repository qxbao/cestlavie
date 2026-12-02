package main

import (
	"compress/gzip"
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
)

//go:embed anchors.yml
var anchorsYAML []byte

const (
	gdpDecimals  = 0
	giniDecimals = 3
)

// Source ids used in the tables (registered in content/world/sources.yml).
const (
	srcWPP       = "wpp2024"
	srcGapminder = "gapminder"
	srcEstimate  = "estimate"
	srcModel     = "model"
)

const firstWPPYear = 1950

// lastWPPYear is the last year of the WPP projection; later years hold its row (estimates).
const lastWPPYear = 2100

// anchorHorizon is the last year the hand-set anchors (GDP growth, prices, employment) are written to. The
// timeline runs past it to the End of the Three Worlds (ADR 0026): GDP keeps the long-run growth, prices keep
// the last anchored inflation rate, and every other anchor holds its last value.
const anchorHorizon = 2075

// Historical baseline in the absence of a national series: 105 boys per 100 girls.
const historicalSexRatio = 105

type anchors struct {
	Urban     map[string]map[int]float64            `yaml:"urban_share"`
	E0        map[string]map[int]float64            `yaml:"e0"`
	U5        map[string]map[int]float64            `yaml:"u5"`
	Gini      map[string]map[int]float64            `yaml:"gini"`
	GDPGrowth map[string][2]float64                 `yaml:"gdp_growth"`
	Faith     map[string]map[int]map[string]float64 `yaml:"faith"`
	Standing  map[string]map[string]map[int]float64 `yaml:"standing"`
	Split     map[int]map[string]float64            `yaml:"vietnam_split"`
	Germany   map[int]germanRegion                  `yaml:"germany_split"`
}

// germanRegion apportions today's German borders. East GDP is a ratio to the
// national per-capita series, while population and births are shares of totals.
type germanRegion struct {
	Population float64 `yaml:"east_population"`
	Births     float64 `yaml:"east_births"`
	GDP        float64 `yaml:"east_gdp_ratio"`
}

// country identifies a national series in the raw sources.
type country struct{ iso3, geo string }

var countries = map[string]country{
	"vietnam": {"VNM", "vnm"}, "china": {"CHN", "chn"}, "usa": {"USA", "usa"},
	"uk": {"GBR", "gbr"}, "russia": {"RUS", "rus"}, "india": {"IND", "ind"},
	"france": {"FRA", "fra"}, "japan": {"JPN", "jpn"},
	"indonesia":   {"IDN", "idn"},
	"korea_north": {"PRK", "prk"}, "korea_south": {"KOR", "kor"},
	"norway":  {"NOR", "nor"},
	"germany": {"DEU", "deu"},
}

// val is one sourced number.
type val struct {
	v   float64
	src string
	est bool
}

// shr is a sourced distribution.
type shr struct {
	src string
	est bool
	v   map[string]float64
}

type yearData struct {
	births, pop, u5, adult, old, e0, gdp, gini val
	maleBirthShare, maternalMortality          val
	urbanShare                                 val
	faith, standing, causeMix                  shr
}

type wppRow struct{ pop, births, lex, q5, q1560, srb float64 }

type sources struct {
	wpp                    map[string]map[int]wppRow  // by ISO3
	pop, cbr, income, gini map[string]map[int]float64 // by Gapminder geo
}

func build(cache, out, lifePath string) error {
	var a anchors
	if err := yaml.Unmarshal(anchorsYAML, &a); err != nil {
		return fmt.Errorf("anchors.yml: %w", err)
	}
	economy, err := readEconomy()
	if err != nil {
		return err
	}
	causes, err := readDeathCauses()
	if err != nil {
		return err
	}
	from, to, ids, err := readWorld(filepath.Join(out, "world.yml"))
	if err != nil {
		return err
	}
	nominalUnits, err := readNominalUnits(lifePath)
	if err != nil {
		return err
	}
	for id := range economy.NominalIncome {
		if !slices.Contains(ids, id) {
			return fmt.Errorf("economy.yml: nominal income anchors for unknown Territory %q", id)
		}
	}
	src, err := loadSources(cache)
	if err != nil {
		return err
	}
	nations := map[string]map[int]*yearData{}
	for _, id := range ids {
		key := seriesKey(id, countries)
		if _, done := nations[key]; done {
			continue
		}
		c, ok := countries[key]
		if !ok {
			return fmt.Errorf("territory %q: no country mapping for %q", id, key)
		}
		n, err := buildNation(key, c, from, to, &a, src)
		if err != nil {
			return err
		}
		nations[key] = n
	}
	rendered := make(map[string]string, len(ids))
	for _, id := range ids {
		rows, err := territoryRows(id, nations[seriesKey(id, countries)], from, to, &a)
		if err != nil {
			return err
		}
		urban := a.Urban[id]
		if len(urban) < 2 {
			return fmt.Errorf("territory %q needs at least two urban_share anchors", id)
		}
		for year, share := range urban {
			if math.IsNaN(share) || share < 0 || share > 1 {
				return fmt.Errorf("territory %q year %d: urban_share %v is outside [0,1]", id, year, share)
			}
		}
		urbanCurve := newCurve(urban)
		for y := from; y <= to; y++ {
			rows[y].urbanShare = val{urbanCurve.at(y, false), "estimate", true}
		}
		economicRows, changes, err := economy.economyFor(id, from, to)
		if err != nil {
			return err
		}
		if err := economy.checkNominalIncome(id, rows, economicRows, changes, nominalUnits[id]); err != nil {
			return err
		}
		mixes, err := causes.mixesFor(id, from, to)
		if err != nil {
			return err
		}
		maternal, err := causes.maternalFor(id, from, to)
		if err != nil {
			return err
		}
		for year, mix := range mixes {
			rows[year].causeMix = mix
			rows[year].maternalMortality = val{maternal.at(year, true) / 100000, srcDeathCauseEstimate, true}
		}
		rendered[id] = render(id, rows, economicRows, changes, from, to)
	}
	for _, id := range ids {
		path := filepath.Join(out, id+".yml")
		if err := os.WriteFile(path, []byte(rendered[id]), 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}

func nationOf(territory string) string { return strings.SplitN(territory, "_", 2)[0] }

func readWorld(path string) (from, to int, ids []string, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, nil, err
	}
	var w struct {
		From        int `yaml:"from"`
		To          int `yaml:"to"`
		Territories []struct {
			ID string `yaml:"id"`
		} `yaml:"territories"`
	}
	if err := yaml.Unmarshal(raw, &w); err != nil {
		return 0, 0, nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, t := range w.Territories {
		ids = append(ids, t.ID)
	}
	return w.From, w.To, ids, nil
}

// seriesKey selects Territory-specific data before falling back to the Country.
func seriesKey[T any](territory string, series map[string]T) string {
	if _, ok := series[territory]; ok {
		return territory
	}
	return nationOf(territory)
}

// --- raw sources ---------------------------------------------------------------------------

func loadSources(cache string) (*sources, error) {
	s := &sources{}
	var err error
	if s.wpp, err = readWPP(filepath.Join(cache, "wpp2024_medium.csv.gz")); err != nil {
		return nil, err
	}
	for name, dst := range map[string]*map[string]map[int]float64{
		"gm_population.csv": &s.pop, "gm_birth_rate.csv": &s.cbr, "gm_income.csv": &s.income, "gm_gini.csv": &s.gini,
	} {
		if *dst, err = readGapminder(filepath.Join(cache, name)); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func readWPP(path string) (map[string]map[int]wppRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w (run `worlddata fetch` first)", err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(gz)
	r.FieldsPerRecord = -1
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimPrefix(h, "ï»¿")] = i
	}
	need := []string{"ISO3_code", "Variant", "Time", "TPopulation1Jan", "Births", "LEx", "Q5", "Q1560", "SRB"}
	for _, n := range need {
		if _, ok := col[n]; !ok {
			return nil, fmt.Errorf("WPP file has no column %s", n)
		}
	}
	want := map[string]bool{}
	for _, c := range countries {
		want[c.iso3] = true
	}
	out := map[string]map[int]wppRow{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		iso := rec[col["ISO3_code"]]
		if !want[iso] || rec[col["Variant"]] != "Medium" {
			continue
		}
		year, err := strconv.Atoi(rec[col["Time"]])
		if err != nil {
			return nil, err
		}
		if year > lastWPPYear { // trailing rows of the file carry no data
			continue
		}
		var row wppRow
		for name, dst := range map[string]*float64{
			"TPopulation1Jan": &row.pop, "Births": &row.births, "LEx": &row.lex, "Q5": &row.q5, "Q1560": &row.q1560, "SRB": &row.srb,
		} {
			if *dst, err = strconv.ParseFloat(rec[col[name]], 64); err != nil {
				return nil, fmt.Errorf("WPP %s %d %s: %w", iso, year, name, err)
			}
		}
		if out[iso] == nil {
			out[iso] = map[int]wppRow{}
		}
		out[iso][year] = row
	}
	return out, nil
}

func readGapminder(path string) (map[string]map[int]float64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("%w (run `worlddata fetch` first)", err)
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	if _, err := r.Read(); err != nil { // header
		return nil, err
	}
	want := map[string]bool{}
	for _, c := range countries {
		want[c.geo] = true
	}
	out := map[string]map[int]float64{}
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if !want[rec[0]] {
			continue
		}
		year, err1 := strconv.Atoi(rec[1])
		v, err2 := strconv.ParseFloat(rec[2], 64)
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("%s: bad row %v", path, rec)
		}
		if out[rec[0]] == nil {
			out[rec[0]] = map[int]float64{}
		}
		out[rec[0]][year] = v
	}
	return out, nil
}

// --- interpolation -------------------------------------------------------------------------

// curve is a piecewise function through points, held constant outside them.
type curve struct {
	ys []int
	vs []float64
}

func newCurve(m map[int]float64) curve {
	c := curve{}
	for y := range m {
		c.ys = append(c.ys, y)
	}
	sort.Ints(c.ys)
	for _, y := range c.ys {
		c.vs = append(c.vs, m[y])
	}
	return c
}

func (c curve) at(y int, logScale bool) float64 {
	n := len(c.ys)
	if n == 0 {
		return 0
	}
	if y <= c.ys[0] {
		return c.vs[0]
	}
	if y >= c.ys[n-1] {
		return c.vs[n-1]
	}
	i := sort.SearchInts(c.ys, y)
	if c.ys[i] == y {
		return c.vs[i]
	}
	t := float64(y-c.ys[i-1]) / float64(c.ys[i]-c.ys[i-1])
	a, b := c.vs[i-1], c.vs[i]
	if logScale {
		return math.Exp(math.Log(a) + t*(math.Log(b)-math.Log(a)))
	}
	return a + t*(b-a)
}

// atOnTrend is the log-scale curve, continued past its last point at the annual rate of its last segment
// (a price index keeps its last anchored inflation instead of freezing).
func (c curve) atOnTrend(y int) float64 {
	n := len(c.ys)
	if n < 2 || y <= c.ys[n-1] {
		return c.at(y, true)
	}
	prev, last := c.ys[n-2], c.ys[n-1]
	rate := math.Log(c.vs[n-1]/c.vs[n-2]) / float64(last-prev)
	return c.vs[n-1] * math.Exp(rate*float64(y-last))
}

// --- national series -----------------------------------------------------------------------

func buildNation(key string, c country, from, to int, a *anchors, s *sources) (map[int]*yearData, error) {
	w := s.wpp[c.iso3]
	if len(w) == 0 {
		return nil, fmt.Errorf("no WPP data for %s", c.iso3)
	}
	w50, ok := w[firstWPPYear]
	if !ok || w[min(to, lastWPPYear)].pop == 0 {
		return nil, fmt.Errorf("WPP data for %s does not cover %d–%d", c.iso3, firstWPPYear, min(to, lastWPPYear))
	}

	popPts := map[int]float64{firstWPPYear: w50.pop * 1000}
	for y, v := range s.pop[c.geo] {
		if y < firstWPPYear {
			popPts[y] = v
		}
	}
	popC := newCurve(popPts)
	cbrPts := map[int]float64{}
	for y, v := range s.cbr[c.geo] {
		cbrPts[y] = v
	}
	cbrC := newCurve(cbrPts)
	e0C := newCurve(withEnd(a.E0[key], firstWPPYear, w50.lex))
	u5C := newCurve(withEnd(a.U5[key], firstWPPYear, w50.q5/1000))
	srbC := newCurve(map[int]float64{1850: historicalSexRatio, firstWPPYear: w50.srb})

	gdp := gdpSeries(s.income[c.geo], a.GDPGrowth[key], anchorHorizon)
	gini := giniSeries(s.gini[c.geo], a.Gini[key])

	out := map[int]*yearData{}
	for y := from; y <= to; y++ {
		d := &yearData{}
		row, ok := w[y]
		src, held := srcWPP, false
		if !ok && y > lastWPPYear { // past the projection: the last projected year holds
			row, ok, src, held = w[lastWPPYear], true, srcEstimate, true
		}
		if ok {
			d.pop = val{row.pop * 1000, src, held}
			d.births = val{row.births * 1000, src, held}
			d.maleBirthShare = val{row.srb / (100 + row.srb), src, held}
			d.e0 = val{row.lex, src, held}
			d.u5 = val{row.q5 / 1000, src, held}
			d.adult = val{row.q1560 / 1000, src, held}
			old, err := solveOld(d.u5.v, d.adult.v, d.e0.v)
			if err != nil {
				return nil, fmt.Errorf("%s %d: %w", key, y, err)
			}
			d.old = val{old, srcModel, true}
		} else {
			_, exact := s.pop[c.geo][y]
			srb := srbC.at(y, false)
			d.maleBirthShare = val{srb / (100 + srb), srcEstimate, true}
			d.pop = val{popC.at(y, true), srcGapminder, !exact}
			d.births = val{d.pop.v * cbrC.at(y, false) / 1000, srcGapminder, true}
			d.e0 = val{e0C.at(y, false), srcEstimate, true}
			d.u5 = val{u5C.at(y, false), srcEstimate, true}
			adult, err := solveAdult(d.u5.v, d.e0.v)
			if err != nil {
				return nil, fmt.Errorf("%s %d: %w", key, y, err)
			}
			d.adult = val{adult, srcModel, true}
			d.old = val{1, srcModel, true}
		}
		d.gdp = gdp(y)
		d.gini = gini(y)
		// Gapminder's early Korean rows reconstruct today's borders. North Korean GDP is also reconstructed.
		if strings.HasPrefix(key, "korea_") && y < firstWPPYear {
			d.pop.est = true
			d.gdp.est = true
		}
		if key == "korea_north" {
			d.gdp.est = true
		}
		out[y] = d
	}
	return out, nil
}

func withEnd(m map[int]float64, y int, v float64) map[int]float64 {
	out := map[int]float64{y: v}
	for k, x := range m {
		if k < y {
			out[k] = x
		}
	}
	return out
}

// gdpSeries extrapolates GDP per capita after the last published year: growth declines linearly from
// growth[0] to growth[1] by the horizon year and stays at growth[1] after it.
func gdpSeries(pts map[int]float64, growth [2]float64, horizon int) func(int) val {
	c := newCurve(pts)
	last := c.ys[len(c.ys)-1]
	return func(y int) val {
		if y <= last {
			_, exact := pts[y]
			return val{c.at(y, true), srcGapminder, !exact}
		}
		v := pts[last]
		for yy := last + 1; yy <= y; yy++ {
			g := growth[0] + (growth[1]-growth[0])*min(1, float64(yy-(last+1))/float64(horizon-(last+1)))
			v *= 1 + g
		}
		return val{v, srcEstimate, true}
	}
}

func giniSeries(published map[int]float64, early map[int]float64) func(int) val {
	pts := map[int]float64{}
	first := math.MaxInt
	for y := range published {
		first = min(first, y)
	}
	for y, v := range early {
		if y < first {
			pts[y] = v
		}
	}
	for y, v := range published {
		pts[y] = v / 100
	}
	c := newCurve(pts)
	return func(y int) val {
		if v, ok := published[y]; ok {
			return val{v / 100, srcGapminder, false}
		}
		if y < first {
			return val{c.at(y, false), srcEstimate, true}
		}
		return val{c.at(y, false), srcGapminder, true}
	}
}

// solveAdult finds 45q15 that makes the model's life expectancy equal e0 (old-age multiplier 1).
func solveAdult(u5, e0 float64) (float64, error) {
	f := func(adult float64) float64 {
		m := content.NewMortality(u5, adult, 1)
		return m.LifeExpectancy()
	}
	return bisect(f, e0, 0.01, 0.98, false)
}

// solveOld finds the old-age multiplier that makes the model's life expectancy equal e0.
func solveOld(u5, adult, e0 float64) (float64, error) {
	f := func(old float64) float64 {
		m := content.NewMortality(u5, adult, old)
		return m.LifeExpectancy()
	}
	return bisect(f, e0, 0.05, 20, true)
}

// bisect solves f(x)=target for a decreasing f on [lo,hi]; unreachable targets clamp to the end.
func bisect(f func(float64) float64, target, lo, hi float64, logScale bool) (float64, error) {
	if f(lo) < target {
		return lo, nil
	}
	if f(hi) > target {
		return hi, nil
	}
	for range 80 {
		mid := (lo + hi) / 2
		if logScale {
			mid = math.Sqrt(lo * hi)
		}
		if f(mid) > target {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2, nil
}

// --- territory rows ------------------------------------------------------------------------

func territoryRows(id string, nation map[int]*yearData, from, to int, a *anchors) (map[int]*yearData, error) {
	faith := faithCurves(a.Faith[id])
	if faith == nil {
		return nil, fmt.Errorf("territory %q: no Faith anchors", id)
	}
	standing := standingCurves(a.Standing[id])

	var split func(int) float64
	german := id == "germany_east" || id == "germany_west"
	var germanyPopulation, germanyBirths, germanyGDP curve
	if german {
		pop, births, gdp := map[int]float64{}, map[int]float64{}, map[int]float64{}
		for year, row := range a.Germany {
			if !positive(row.Population) || row.Population >= 1 || !positive(row.Births) || row.Births >= 1 ||
				!positive(row.GDP) || row.GDP > 1 {
				return nil, fmt.Errorf("germany_split %d has an invalid population share, birth share or GDP ratio", year)
			}
			pop[year], births[year], gdp[year] = row.Population, row.Births, row.GDP
		}
		if !positive(pop[from]) || !positive(pop[min(to, anchorHorizon)]) {
			return nil, fmt.Errorf("germany_split must cover %d–%d", from, min(to, anchorHorizon))
		}
		germanyPopulation, germanyBirths, germanyGDP = newCurve(pop), newCurve(births), newCurve(gdp)
	}
	if strings.HasPrefix(id, "vietnam_") {
		part := strings.TrimPrefix(id, "vietnam_")
		pts := map[int]float64{}
		for y, m := range a.Split {
			v, ok := m[part]
			if !ok {
				return nil, fmt.Errorf("vietnam_split %d has no %q", y, part)
			}
			pts[y] = v
		}
		c := newCurve(pts)
		split = func(y int) float64 { return c.at(y, false) }
	}

	out := map[int]*yearData{}
	for y := from; y <= to; y++ {
		d := *nation[y]
		if split != nil || german {
			var popShare, birthShare float64
			gdpRatio := 1.0
			if german {
				popShare = germanyPopulation.at(y, false)
				birthShare = germanyBirths.at(y, false)
				gdpRatio = germanyGDP.at(y, false)
				if id == "germany_west" {
					// Preserve national GDP when the two estimates are recombined.
					gdpRatio = (1 - popShare*gdpRatio) / (1 - popShare)
					popShare, birthShare = 1-popShare, 1-birthShare
				}
			} else {
				popShare = split(y)
				birthShare = popShare
			}
			// Regional values are the national values scaled or inherited: always estimates.
			for _, p := range []*val{&d.u5, &d.adult, &d.old, &d.e0, &d.gdp, &d.gini, &d.maleBirthShare} {
				p.est = true
			}
			d.pop = val{d.pop.v * popShare, d.pop.src, true}
			d.births = val{d.births.v * birthShare, d.births.src, true}
			d.gdp.v *= gdpRatio
		}
		d.faith = shr{srcEstimate, true, roundShares(faith(y))}
		st := map[string]float64{}
		var sum float64
		for cat, c := range standing {
			v := math.Max(0, c.at(y, false))
			st[cat] = v
			sum += v
		}
		st["free"] = 1 - sum
		d.standing = shr{srcEstimate, true, roundShares(st)}
		out[y] = &d
	}
	return out, nil
}

func faithCurves(anch map[int]map[string]float64) func(int) map[string]float64 {
	if len(anch) == 0 {
		return nil
	}
	cats := map[string]map[int]float64{}
	for y, m := range anch {
		for _, id := range content.FaithIDs {
			if cats[id] == nil {
				cats[id] = map[int]float64{}
			}
			cats[id][y] = m[id]
		}
	}
	curves := map[string]curve{}
	for id, pts := range cats {
		curves[id] = newCurve(pts)
	}
	return func(y int) map[string]float64 {
		out := map[string]float64{}
		var sum float64
		for _, id := range content.FaithIDs {
			out[id] = curves[id].at(y, false)
			sum += out[id]
		}
		for id := range out {
			out[id] /= sum
		}
		return out
	}
}

func standingCurves(anch map[string]map[int]float64) map[string]curve {
	out := map[string]curve{}
	for cat, pts := range anch {
		out[cat] = newCurve(pts)
	}
	return out
}

// roundShares rounds to 4 decimals and puts the rounding remainder on the largest category so
// the shares sum to exactly 1.
func roundShares(m map[string]float64) map[string]float64 {
	out := map[string]float64{}
	var sum float64
	best := ""
	for k, v := range m {
		out[k] = math.Round(v*1e4) / 1e4
		sum += out[k]
		if best == "" || out[k] > out[best] || (out[k] == out[best] && k < best) {
			best = k
		}
	}
	out[best] = math.Round((out[best]+1-sum)*1e4) / 1e4
	return out
}

// --- output --------------------------------------------------------------------------------

func render(id string, rows map[int]*yearData, economicRows map[int]economyYear, changes []content.CurrencyChange, from, to int) string {
	var b strings.Builder
	b.WriteString("# yaml-language-server: $schema=../schema/world-territory.schema.json\n")
	b.WriteString("# GENERATED by tools/worlddata from the raw sources, anchors.yml, economy.yml and death_causes.yml.\n")
	b.WriteString("# Do not edit by hand: change the generator or the anchors and rebuild (`make world-data`).\n")
	b.WriteString("# Every value is [number, source id, estimated]; shares carry one source and flag per distribution.\n")
	fmt.Fprintf(&b, "territory: %s\n", id)
	renderCurrencyChanges(&b, changes)
	b.WriteString("years:\n")
	for y := from; y <= to; y++ {
		d := rows[y]
		fmt.Fprintf(&b, "  %d: {births: %s, male_birth_share: %s, urban_share: %s, pop: %s, u5: %s, adult: %s, old: %s, e0: %s, gdp: %s, gini: %s, faith: %s, standing: %s",
			y, fv(d.births, 0), fv(d.maleBirthShare, 6), fv(d.urbanShare, 5), fv(d.pop, 0), fv(d.u5, 5), fv(d.adult, 5), fv(d.old, 4), fv(d.e0, 2), fv(d.gdp, gdpDecimals), fv(d.gini, giniDecimals),
			fs(d.faith, content.FaithIDs), fs(d.standing, content.StandingIDs))
		renderEconomy(&b, economicRows[y])
		fmt.Fprintf(&b, ", cause_mix: %s, maternal_mortality: %s", fs(d.causeMix, content.DeathCauseIDs[:]), fv(d.maternalMortality, 7))
		b.WriteString("}\n")
	}
	return b.String()
}

func fv(v val, decimals int) string {
	return fmt.Sprintf("[%s, %s, %t]", strconv.FormatFloat(v.v, 'f', decimals, 64), v.src, v.est)
}

func fs(s shr, order []string) string {
	var parts []string
	for _, id := range order {
		if v := s.v[id]; v != 0 {
			parts = append(parts, fmt.Sprintf("%s: %s", id, strconv.FormatFloat(v, 'f', -1, 64)))
		}
	}
	return fmt.Sprintf("{s: %s, e: %t, v: {%s}}", s.src, s.est, strings.Join(parts, ", "))
}
