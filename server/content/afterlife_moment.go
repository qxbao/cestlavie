package content

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// afterlifeMomentFiles is the file prefix of the Afterlife Moments (schema afterlife_moments.schema.json);
// the other files of moments/ are Life Moments.
const afterlifeMomentFiles = "moments/afterlife_"

// MaxRealmYear is the largest Realm year an Afterlife Moment can name.
const MaxRealmYear = 1000

// AfterlifeMoment is a small passive line of a Realm year with no choice. Like a Life Moment it is drawn on
// its own stream, but it nudges the Realm's own stats (the Cosmology's) instead of the Life stats.
type AfterlifeMoment struct {
	CardMeta `yaml:",inline"`
	ID       string         `yaml:"id"`
	Text     string         `yaml:"text"`
	Realms   []string       `yaml:"realms"` // Realm ids; a trailing * matches a prefix
	Years    []int          `yaml:"years"`  // [min, max] year in the Afterlife (Realm year), both included; absent = any
	When     string         `yaml:"when"`
	Weight   float64        `yaml:"weight"`
	Once     *bool          `yaml:"once"` // default true
	Cooldown int            `yaml:"cooldown"`
	Effects  map[string]int `yaml:"effects"`
	Tone     string         `yaml:"tone"`

	program *vm.Program
}

// Single reports whether the Moment is drawn at most once per Afterlife.
func (m *AfterlifeMoment) Single() bool { return m.Once == nil || *m.Once }

// Ready reports whether a Moment last drawn in Afterlife year `last` (0 = never) may be drawn in `year`. A
// repeatable Moment waits out its cooldown; a single one returns only after `recycle` years (0 = never), so a
// long Afterlife does not run out of lines.
func (m *AfterlifeMoment) Ready(last, year, recycle int) bool {
	if last == 0 {
		return true
	}
	if m.Single() {
		return recycle > 0 && year-last >= recycle
	}
	return year-last >= m.Cooldown
}

// InRealm reports whether the Moment can happen in the Realm.
func (m *AfterlifeMoment) InRealm(realm string) bool {
	return slices.ContainsFunc(m.Realms, func(p string) bool { return realmMatches(p, realm) })
}

func realmMatches(pattern, realm string) bool {
	if prefix, ok := strings.CutSuffix(pattern, "*"); ok {
		return strings.HasPrefix(realm, prefix)
	}
	return pattern == realm
}

// InYears reports whether the Realm year is within the Moment's band.
func (m *AfterlifeMoment) InYears(year int) bool {
	return len(m.Years) != 2 || year >= m.Years[0] && year <= m.Years[1]
}

// Eligible reports whether the Moment's condition holds for env.
func (m *AfterlifeMoment) Eligible(env Env) (bool, error) {
	if m.program == nil {
		return true, nil
	}
	out, err := expr.Run(m.program, env)
	if err != nil {
		return false, fmt.Errorf("afterlife moment %q: %w", m.ID, err)
	}
	ok, _ := out.(bool)
	return ok, nil
}

// AfterlifeLedger configures the Afterlife's ledger lines (content/afterlife/cycle.yml `ledger`): how many
// Moments a Realm year draws and the templates of the system lines the engine builds from data it holds.
// All of it is optional: without PerYear there is no Moment stream.
type AfterlifeLedger struct {
	// PerYear are the weights of drawing 0, 1, 2, ... Afterlife Moments in a year.
	PerYear []float64 `yaml:"per_year"`
	// EffectChance is the chance a drawn Moment's stat nudges apply (0 = default 1, always): the Realm stats
	// drive the Afterlife's length, so a Moment stream of many lines must not move it much.
	EffectChance float64 `yaml:"effect_chance"`
	// RecycleAfter is the number of years after which a single Moment can be drawn again (0 = never).
	RecycleAfter int `yaml:"recycle_after"`
	// Offering is the line of a year the living gave offerings; {n} is the Veneration gained.
	Offering string `yaml:"offering"`
	// Born, Married and Died tell of a descendant; {name} is the Figure. BlessedDied and HauntedDied tell of
	// the death of a Figure the Soul blessed or haunted.
	Born        string `yaml:"born"`
	Married     string `yaml:"married"`
	Died        string `yaml:"died"`
	BlessedDied string `yaml:"blessed_died"`
	HauntedDied string `yaml:"haunted_died"`
	// RealmYears is the milestone of years spent in the Realm; {noi} (the Realm name) and {years} are replaced.
	RealmYears RealmYearsLine `yaml:"realm_years"`
}

// RealmYearsLine is shown in the year the Soul has spent one of Years years in its Realm.
type RealmYearsLine struct {
	Years []int  `yaml:"years"`
	Text  string `yaml:"text"`
}

// loadAfterlifeMoments reads moments/afterlife_*.yml (absent is fine). It runs after the Realms and the
// Life Moments are loaded, since it checks against both.
func (b *Bundle) loadAfterlifeMoments(files map[string][]byte, add func(file string, err error)) {
	var names []string
	for name := range files {
		if strings.HasPrefix(name, afterlifeMomentFiles) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	seen := map[string]bool{}
	for _, m := range b.Moments {
		seen[m.ID] = true
	}
	for _, name := range names {
		var ms []*AfterlifeMoment
		if err := decode(files[name], &ms); err != nil {
			add(name, err)
			continue
		}
		for _, m := range ms {
			switch {
			case m == nil || m.ID == "":
				add(name, errors.New("afterlife moment is missing an id"))
			case seen[m.ID] || b.byID[m.ID] != nil:
				add(name, fmt.Errorf("afterlife moment %q has a duplicate id", m.ID))
			default:
				seen[m.ID] = true
				b.AfterlifeMoments = append(b.AfterlifeMoments, m)
				for _, err := range b.checkAfterlifeMoment(m) {
					add(name, err)
				}
			}
		}
	}
	sort.Slice(b.AfterlifeMoments, func(i, j int) bool { return b.AfterlifeMoments[i].ID < b.AfterlifeMoments[j].ID })
}

func (b *Bundle) checkAfterlifeMoment(m *AfterlifeMoment) []error {
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("afterlife moment %q: "+format, append([]any{m.ID}, a...)...))
	}
	errs = append(errs, b.checkMeta(fmt.Sprintf("afterlife moment %q", m.ID), m.CardMeta)...)
	if m.Brief != "" {
		bad("an Afterlife Moment has no brief")
	}
	if !strings.HasPrefix(m.ID, "am_") || strings.Contains(m.ID, ":") {
		bad("id must start with am_ and must not contain ':'")
	}
	if len(strings.TrimSpace(m.Text)) < 8 {
		bad("text is too short")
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
	if m.Cooldown < 0 || m.Cooldown > MaxMomentCooldown {
		bad("cooldown %d is outside 1-%d", m.Cooldown, MaxMomentCooldown)
	}
	if len(m.Years) != 0 && (len(m.Years) != 2 || m.Years[0] < 1 || m.Years[1] > MaxRealmYear || m.Years[0] > m.Years[1]) {
		bad("years must be [min, max] within [1,%d]", MaxRealmYear)
		m.Years = nil
	}
	if m.When != "" {
		p, err := expr.Compile(m.When, expr.Env(Env{}), expr.AsBool())
		if err != nil {
			bad("when expression %q is invalid: %v", m.When, err)
		}
		m.program = p
	}
	if len(m.Realms) == 0 {
		bad("needs at least one Realm")
	}
	for stat, d := range m.Effects {
		if d < -MomentStatLimit || d > MomentStatLimit {
			bad("effect %s %d is outside ±%d", stat, d, MomentStatLimit)
		}
	}
	for _, pattern := range m.Realms {
		matched := false
		for _, r := range b.Afterlife.Realms {
			if !realmMatches(pattern, r.ID) {
				continue
			}
			matched = true
			co := b.Afterlife.Cosmology(r.Cosmology)
			for stat := range m.Effects {
				if co == nil || !slices.ContainsFunc(co.Stats, func(s AfterStat) bool { return s.ID == stat }) {
					bad("effect %q is not a stat of the Cosmology of Realm %q", stat, r.ID)
				}
			}
		}
		if !matched { // never eligible
			bad("realms %q matches no Realm", pattern)
		}
	}
	return errs
}

// checkAfterlifeLedger validates the Afterlife ledger settings of the Cycle.
func (b *Bundle) checkAfterlifeLedger(l *AfterlifeLedger, bad func(error)) {
	f := func(format string, args ...any) { bad(fmt.Errorf("cycle ledger: "+format, args...)) }
	if len(l.PerYear) > 0 {
		var sum float64
		for _, w := range l.PerYear {
			if w < 0 || math.IsNaN(w) || math.IsInf(w, 0) {
				f("per_year weights must be >= 0")
			}
			sum += w
		}
		if len(l.PerYear) > maxMomentsPerYear+1 || sum <= 0 {
			f("per_year needs at most %d weights with a positive sum", maxMomentsPerYear+1)
		}
	}
	if l.EffectChance < 0 || l.EffectChance > 1 {
		f("effect_chance must be within [0,1]")
	}
	if l.RecycleAfter < 0 || l.RecycleAfter > MaxRealmYear {
		f("recycle_after must be within [0,%d]", MaxRealmYear)
	}
	if l.Offering != "" && !strings.Contains(l.Offering, "{n}") {
		f("offering needs an {n} placeholder")
	}
	for name, t := range map[string]string{"born": l.Born, "married": l.Married, "died": l.Died, "blessed_died": l.BlessedDied, "haunted_died": l.HauntedDied} {
		if t != "" && !strings.Contains(t, "{name}") {
			f("%s needs a {name} placeholder", name)
		}
	}
	if r := l.RealmYears; r.Text != "" || len(r.Years) > 0 {
		if !strings.Contains(r.Text, "{years}") || len(r.Years) == 0 {
			f("realm_years needs years and a {years} placeholder")
		}
		for _, y := range r.Years {
			if y < 1 || y > MaxRealmYear {
				f("realm_years: %d is outside [1,%d]", y, MaxRealmYear)
			}
		}
	}
}
