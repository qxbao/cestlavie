package content

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Tones colour a ledger line.
const (
	ToneGood  = "good"
	ToneHard  = "hard"
	TonePlain = "plain"
)

// MomentStats are the stats a Moment may nudge, each by at most MomentStatLimit.
var MomentStats = []string{StatHealth, StatHappiness, StatRelations, StatKnowledge, StatDevotion}

const (
	MomentStatLimit   = 3   // largest stat nudge of a Moment
	MomentMoneyLimit  = 0.1 // largest Money nudge, in years of median income
	maxMomentsPerYear = 6
)

// MomentEffects are the tiny nudges of a Moment (schema moments.schema.json).
type MomentEffects struct {
	Health    int     `yaml:"health"`
	Happiness int     `yaml:"happiness"`
	Relations int     `yaml:"relations"`
	Knowledge int     `yaml:"knowledge"`
	Devotion  int     `yaml:"devotion"`
	Money     float64 `yaml:"money"`
}

// Stat returns the nudge of a stat by name (0 if it is not a Moment stat).
func (e MomentEffects) Stat(name string) int {
	switch name {
	case StatHealth:
		return e.Health
	case StatHappiness:
		return e.Happiness
	case StatRelations:
		return e.Relations
	case StatKnowledge:
		return e.Knowledge
	case StatDevotion:
		return e.Devotion
	}
	return 0
}

// Moment is a small passive line of everyday life with no choice, drawn on the per-year Moment stream.
type Moment struct {
	CardMeta `yaml:",inline"`
	ID       string        `yaml:"id"`
	Text     string        `yaml:"text"`
	Ages     []int         `yaml:"ages"` // [min, max], both included
	When     string        `yaml:"when"`
	Weight   float64       `yaml:"weight"` // default 1
	Once     *bool         `yaml:"once"`   // default true
	Effects  MomentEffects `yaml:"effects"`
	Tone     string        `yaml:"tone"` // default plain

	program *vm.Program
	bucket  *bucket
}

// Single reports whether the Moment is drawn at most once per Life.
func (m *Moment) Single() bool { return m.Once == nil || *m.Once }

// InBucket is Event.InBucket for a Moment: a Moment with a brief is drawn only in that Territory and period.
func (m *Moment) InBucket(territory string, year int) bool {
	return m.bucket == nil || m.bucket.territory == territory && year >= m.bucket.from && year <= m.bucket.to
}

// InAges reports whether age is within the Moment's band.
func (m *Moment) InAges(age int) bool { return age >= m.Ages[0] && age <= m.Ages[1] }

// Eligible reports whether the Moment's condition holds for env.
func (m *Moment) Eligible(env Env) (bool, error) {
	if m.program == nil {
		return true, nil
	}
	out, err := expr.Run(m.program, env)
	if err != nil {
		return false, fmt.Errorf("moment %q: %w", m.ID, err)
	}
	ok, _ := out.(bool)
	return ok, nil
}

// MomentConfig is the Moment stream's configuration (life.yml `moments`).
type MomentConfig struct {
	// PerYear are the weights of drawing 0, 1, 2, … Moments in a year.
	PerYear []float64 `yaml:"per_year"`
}

// SystemLines are the ledger lines the engine builds from data it holds; the Vietnamese templates live here
// (ADR 0003), never in Go.
type SystemLines struct {
	Cohort CohortLine `yaml:"cohort"`
	Stats  []StatLine `yaml:"stats"`
}

// CohortLine is the birth-cohort survival milestone. {territory} and {pct} are replaced.
type CohortLine struct {
	Ages []int  `yaml:"ages"`
	Text string `yaml:"text"`
}

// Statistic metrics of a StatLine.
const (
	MetricLifeExpectancy = "e0"    // life expectancy at birth, years
	MetricGDP            = "gdp"   // GDP per capita, thousand international dollars
	MetricUrban          = "urban" // urban share, percent
)

// StatLine is a sourced statistic line of the Territory–year, shown at life-stage ages.
// {territory}, {year} and {value} are replaced; the line carries the source name.
type StatLine struct {
	ID     string `yaml:"id"`
	Metric string `yaml:"metric"`
	Ages   []int  `yaml:"ages"`
	Text   string `yaml:"text"`
}

// loadMoments reads moments/*.yml (absent or empty is fine).
func (b *Bundle) loadMoments(files map[string][]byte, add func(file string, err error)) {
	var names []string
	for name := range files {
		if strings.HasPrefix(name, "moments/") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	seen := map[string]bool{}
	for _, name := range names {
		var ms []*Moment
		if err := decode(files[name], &ms); err != nil {
			add(name, err)
			continue
		}
		for _, m := range ms {
			switch {
			case m == nil || m.ID == "":
				add(name, errors.New("moment is missing an id"))
			case seen[m.ID]:
				add(name, fmt.Errorf("moment %q has a duplicate id", m.ID))
			case b.byID[m.ID] != nil:
				add(name, fmt.Errorf("moment %q has the id of an event", m.ID))
			default:
				seen[m.ID] = true
				b.Moments = append(b.Moments, m)
				for _, err := range b.checkMoment(m) {
					add(name, err)
				}
			}
		}
	}
	sort.Slice(b.Moments, func(i, j int) bool { return b.Moments[i].ID < b.Moments[j].ID })
}

func (b *Bundle) checkMoment(m *Moment) []error {
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("moment %q: "+format, append([]any{m.ID}, a...)...))
	}
	errs = append(errs, b.checkMeta(fmt.Sprintf("moment %q", m.ID), m.CardMeta)...)
	if len(strings.TrimSpace(m.Text)) < 8 {
		bad("text is too short")
	}
	agesOK := len(m.Ages) == 2 && m.Ages[0] >= 0 && m.Ages[1] <= MaxAge && m.Ages[0] <= m.Ages[1]
	if !agesOK {
		bad("ages must be [min, max] within [0,%d]", MaxAge)
		m.Ages = []int{0, 0} // keep the draw safe; the load fails anyway
	}
	if m.Weight < 0 || math.IsNaN(m.Weight) || math.IsInf(m.Weight, 0) {
		bad("weight must be > 0")
	}
	if m.Weight == 0 {
		m.Weight = 1
	}
	if m.Tone == "" {
		m.Tone = TonePlain
	}
	if !slices.Contains([]string{ToneGood, ToneHard, TonePlain}, m.Tone) {
		bad("tone %q must be good, hard or plain", m.Tone)
	}
	if strings.Contains(m.ID, ":") {
		bad("id must not contain ':'")
	}
	for _, s := range MomentStats {
		if d := m.Effects.Stat(s); d < -MomentStatLimit || d > MomentStatLimit {
			bad("effect %s %d is outside ±%d", s, d, MomentStatLimit)
		}
	}
	if x := m.Effects.Money; math.IsNaN(x) || math.Abs(x) > MomentMoneyLimit {
		bad("effect money %v is outside ±%v", x, MomentMoneyLimit)
	}
	if m.When != "" {
		p, err := expr.Compile(m.When, expr.Env(Env{}), expr.AsBool())
		if err != nil {
			bad("when expression %q is invalid: %v", m.When, err)
		}
		m.program = p
	}
	if terr, period, ok := strings.Cut(m.Brief, "/"); ok {
		from, to, _ := strings.Cut(period, "-")
		f, err1 := strconv.Atoi(from)
		t, err2 := strconv.Atoi(to)
		if err1 != nil || err2 != nil {
			bad("brief %q must be <territory>/<from>-<to>", m.Brief)
		} else {
			m.bucket = &bucket{territory: terr, from: f, to: t}
			// Never eligible: nobody can be that young in the period (the timeline starts in 1850).
			if agesOK && t-m.Ages[0] < 1850 {
				bad("ages %v can never be lived in %s", m.Ages, m.Brief)
			}
		}
	}
	return errs
}

// checkMomentConfig validates the Moment stream and system line settings of life.yml.
func (b *Bundle) checkMomentConfig(add func(file string, err error)) {
	l, bad := &b.Life, func(format string, a ...any) { add("life.yml", fmt.Errorf(format, a...)) }
	if m := l.Moments; m != nil {
		var sum float64
		for _, w := range m.PerYear {
			if w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
				bad("moments.per_year weights must be >= 0")
			}
			sum += w
		}
		if n := len(m.PerYear); n < 1 || n > maxMomentsPerYear+1 || sum <= 0 {
			bad("moments.per_year needs 1–%d weights with a positive sum", maxMomentsPerYear+1)
		}
	}
	s := l.SystemLines
	if s == nil {
		return
	}
	if s.Cohort.Text != "" && (!strings.Contains(s.Cohort.Text, "{pct}") || len(s.Cohort.Ages) == 0) {
		bad("system_lines.cohort needs ages and a {pct} placeholder")
	}
	ageSets := [][]int{s.Cohort.Ages}
	ids := map[string]bool{}
	for _, st := range s.Stats {
		if st.ID == "" || ids[st.ID] || strings.Contains(st.ID, ":") {
			bad("system_lines.stats: empty or duplicate id %q", st.ID)
		}
		ids[st.ID] = true
		if !slices.Contains([]string{MetricLifeExpectancy, MetricGDP, MetricUrban}, st.Metric) {
			bad("system_lines.stats[%s]: unknown metric %q", st.ID, st.Metric)
		}
		if len(st.Ages) == 0 || !strings.Contains(st.Text, "{value}") {
			bad("system_lines.stats[%s] needs ages and a {value} placeholder", st.ID)
		}
		ageSets = append(ageSets, st.Ages)
	}
	for _, ages := range ageSets {
		for _, a := range ages {
			if a < 1 || a >= MaxAge {
				bad("system_lines: age %d is outside [1,%d)", a, MaxAge)
			}
		}
	}
}
