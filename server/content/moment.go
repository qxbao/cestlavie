package content

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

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
	// MaxMomentCooldown is the longest cooldown of a repeatable Moment, in years.
	MaxMomentCooldown = 50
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
	Weight   float64       `yaml:"weight"`   // default 1
	Once     *bool         `yaml:"once"`     // default true
	Cooldown int           `yaml:"cooldown"` // with once: false, years before the same Moment can come again (0 = none)
	Effects  MomentEffects `yaml:"effects"`
	Tone     string        `yaml:"tone"`    // default plain
	Facts    *FactHook     `yaml:"facts"`   // facts the Moment sets or clears (ADR 0012)
	Imprint  string        `yaml:"imprint"` // an Imprint the Life earns, acting from the next Life on (ADR 0030)
	Kin      []KinHook     `yaml:"kin"`     // the Moment deepens (or strains) a bond with a kind of Figure (ADR 0013)

	program *vm.Program
	confine confinement // the confinement conditions its `when` reads (ADR 0015)
	bucket  *bucket
}

// Single reports whether the Moment is drawn at most once per Life.
func (m *Moment) Single() bool { return m.Once == nil || *m.Once }

// Ready reports whether a Moment last drawn in year `last` (0 = never) may be drawn in `year`: a single
// Moment never comes back, a repeatable one waits out its Cooldown.
func (m *Moment) Ready(last, year int) bool {
	if last == 0 {
		return true
	}
	return !m.Single() && year-last >= m.Cooldown
}

// ForOrigin is Event.ForOrigin for a Moment (a Moment is never a defining event).
func (m *Moment) ForOrigin(origin string) bool {
	return m.bucket == nil || len(m.bucket.natives) == 0 || slices.Contains(m.bucket.natives, origin)
}

// InBucket is Event.InBucket for a Moment: a Moment with a brief is drawn only in that Territory and period.
func (m *Moment) InBucket(territory string, year int) bool {
	return m.bucket == nil || m.bucket.territory == territory && year >= m.bucket.from && year <= m.bucket.to
}

// InAges reports whether age is within the Moment's band.
func (m *Moment) InAges(age int) bool { return age >= m.Ages[0] && age <= m.Ages[1] }

// Eligible reports whether the Moment's condition holds for env, an Env (see Event.Eligible on boxing it once).
func (m *Moment) Eligible(env any) (bool, error) {
	if m.program == nil {
		return true, nil
	}
	out, err := run(m.program, env)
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
	// Occupation is the milestone of years held in the current Occupation; Figures are the age milestones of
	// the people around the Life; Money are the first-savings, debt-cleared and net-worth milestones.
	Occupation OccupationLine `yaml:"occupation"`
	Figures    []FigureLine   `yaml:"figures"`
	Money      MoneyLines     `yaml:"money"`
	// Faith is the line a Conversion adds to its outcome, so a change of Faith never passes unseen (optional).
	Faith FaithLine `yaml:"faith"`
}

// FaithLine closes the ledger line of an outcome that changes the Life's Faith. {dao} is replaced by the new
// Faith's name from Names (a Faith without a name adds no line).
type FaithLine struct {
	Text  string            `yaml:"text"`
	Names map[string]string `yaml:"names"`
	// JudgedAs opens the Judgment text of a Life of no religion, judged as its Territory's default Faith ({dao}).
	JudgedAs string `yaml:"judged_as"`
}

// OccupationLine is shown when the Life has held its Occupation for one of Years years.
// {job} and {years} are replaced.
type OccupationLine struct {
	Years []int  `yaml:"years"`
	Text  string `yaml:"text"`
}

// FigureLine is shown in the year a living Figure of one of Roles reaches one of Ages. {name} and {age} are replaced.
type FigureLine struct {
	Roles []string `yaml:"roles"`
	Ages  []int    `yaml:"ages"`
	Text  string   `yaml:"text"`
}

// MoneyLines are the money milestones, each shown once (the debt one every time a debt is cleared).
// From is the earliest age; NetWorth.Years are multiples of the Territory-year's median income and {n} is replaced.
type MoneyLines struct {
	FromAge      int          `yaml:"from_age"`
	FirstSavings string       `yaml:"first_savings"`
	DebtCleared  string       `yaml:"debt_cleared"`
	NetWorth     NetWorthLine `yaml:"net_worth"`
}

// NetWorthLine is shown once for each multiple of the median yearly income the Life's net worth first reaches.
type NetWorthLine struct {
	Years []int  `yaml:"years"`
	Text  string `yaml:"text"`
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
		if strings.HasPrefix(name, "moments/") && !strings.HasPrefix(name, afterlifeMomentFiles) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	seen := map[string]bool{}
	decoded, decodeErrs := decodeFiles[[]*Moment](files, names)
	for i, name := range names {
		ms := decoded[i]
		if err := decodeErrs[i]; err != nil {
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
	for _, m := range b.Moments {
		if len(m.Heavy) > 0 {
			if b.heavyMoments == nil {
				b.heavyMoments = map[string][]string{}
			}
			b.heavyMoments[m.ID] = m.Heavy
		}
	}
}

func (b *Bundle) checkMoment(m *Moment) []error {
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("moment %q: "+format, append([]any{m.ID}, a...)...))
	}
	errs = append(errs, b.checkMeta(fmt.Sprintf("moment %q", m.ID), m.CardMeta)...)
	errs = append(errs, b.checkHeavy(fmt.Sprintf("moment %q", m.ID), m.Heavy, false, []string{m.Text})...)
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
	if m.Cooldown < 0 || m.Cooldown > MaxMomentCooldown {
		bad("cooldown %d is outside 1–%d", m.Cooldown, MaxMomentCooldown)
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
		p, err := compileCond(m.When)
		if err != nil {
			bad("when expression %q is invalid: %v", m.When, err)
		}
		m.program = p
		m.confine = confinementOf(m.When)
		errs = append(errs, b.checkFactRefs(fmt.Sprintf("moment %q when", m.ID), m.When)...)
	}
	errs = append(errs, b.checkFactHook(fmt.Sprintf("moment %q", m.ID), m.Facts)...)
	errs = append(errs, b.checkKinHooks(fmt.Sprintf("moment %q", m.ID), m.Kin)...)
	if m.Imprint != "" && b.Afterlife.Imprint(m.Imprint) == nil {
		bad("broken reference imprint=%q", m.Imprint)
	}
	if terr, period, ok := strings.Cut(m.Brief, "/"); ok {
		from, to, _ := strings.Cut(period, "-")
		f, err1 := strconv.Atoi(from)
		t, err2 := strconv.Atoi(to)
		if err1 != nil || err2 != nil {
			bad("brief %q must be <territory>/<from>-<to>", m.Brief)
		} else {
			m.bucket = b.bucketOf(m.Brief, terr, f, t)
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
	if o := s.Occupation; o.Text != "" || len(o.Years) > 0 {
		if !strings.Contains(o.Text, "{years}") || len(o.Years) == 0 {
			bad("system_lines.occupation needs years and a {years} placeholder")
		}
		for _, y := range o.Years {
			if y < 1 || y > MaxAge {
				bad("system_lines.occupation: %d years is outside [1,%d]", y, MaxAge)
			}
		}
	}
	for i, f := range s.Figures {
		if len(f.Roles) == 0 || len(f.Ages) == 0 || !strings.Contains(f.Text, "{name}") {
			bad("system_lines.figures[%d] needs roles, ages and a {name} placeholder", i)
		}
		for _, r := range f.Roles {
			if !slices.Contains(Roles, r) {
				bad("system_lines.figures[%d]: unknown role %q", i, r)
			}
		}
		ageSets = append(ageSets, f.Ages)
	}
	if m := s.Money; m.FirstSavings != "" || m.DebtCleared != "" || m.NetWorth.Text != "" {
		if m.FromAge < 0 || m.FromAge >= MaxAge || (m.NetWorth.Text != "" && (len(m.NetWorth.Years) == 0 || !strings.Contains(m.NetWorth.Text, "{n}"))) {
			bad("system_lines.money needs a from_age within [0,%d) and net_worth years with a {n} placeholder", MaxAge)
		}
		for _, n := range m.NetWorth.Years {
			if n < 1 {
				bad("system_lines.money.net_worth: %d must be >= 1", n)
			}
		}
	}
	for _, ages := range ageSets {
		for _, a := range ages {
			if a < 1 || a >= MaxAge {
				bad("system_lines: age %d is outside [1,%d)", a, MaxAge)
			}
		}
	}
}
