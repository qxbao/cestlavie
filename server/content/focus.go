package content

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/expr-lang/expr/vm"
)

// MaxFocusAge is the last age a Focus band may cover.
const MaxFocusAge = 120

// FirstFocusAge is the age from which a Life chooses a Focus (younger Lives have none).
const FirstFocusAge = 6

// JobSkill is the pseudo Skill id a Focus uses for "the Skill of the held Occupation".
const JobSkill = "job"

// AdultFocusIDs are the Focus ids of ages 18–64. Saved choice logs name them, so they never change.
var AdultFocusIDs = []string{"work", "balanced", "family-friends", "health", "self-improvement", "hobby"}

// Focus is one entry of an age-banded Focus set (focuses.yml, schema focuses.schema.json). The same id may
// appear in several bands (balanced, hobby…) so a choice survives a change of band when it still makes sense.
type Focus struct {
	ID     string `yaml:"id"`
	Name   string `yaml:"name"`
	MinAge int    `yaml:"min_age"`
	MaxAge int    `yaml:"max_age"`
	// When is an optional condition (e.g. schooling is plausible); RequiresJob needs a held Occupation.
	When        string `yaml:"when"`
	RequiresJob bool   `yaml:"requires_job"`
	// Default marks the band's fallback. It has no When, no effects, and exactly one covers every age.
	Default bool `yaml:"default"`
	// Status replaces the context line while this Focus is active ("Đi học").
	Status string `yaml:"status"`
	// Yearly effects: Stats deltas, Skill deltas (id or JobSkill) and money as a fraction of the median income.
	Stats   map[string]int `yaml:"stats"`
	Skills  map[string]int `yaml:"skills"`
	Money   float64        `yaml:"money"`
	Hobbies bool           `yaml:"hobbies"` // owned hobbies pay their Happiness this year
	program *vm.Program
}

// FocusStatus is a context line for a Life without an Occupation, the first that matches wins.
type FocusStatus struct {
	MinAge  int    `yaml:"min_age"`
	MaxAge  int    `yaml:"max_age"`
	When    string `yaml:"when"`
	Text    string `yaml:"text"`
	program *vm.Program
}

// InBand reports whether the Focus belongs to the band of age.
func (f *Focus) InBand(age int) bool { return age >= f.MinAge && age <= f.MaxAge }

// Conditional reports whether Available needs the full environment.
func (f *Focus) Conditional() bool { return f.program != nil }

// Available checks the band and When; hasJob says whether an Occupation is held.
func (f *Focus) Available(env Env, hasJob bool) bool {
	return f.InBand(env.Age) && (!f.RequiresJob || hasJob) && matches(f.program, env)
}

// StatusFor returns the context line for env, or "".
func (b *Bundle) StatusFor(env Env) string {
	for _, s := range b.FocusStatuses {
		if env.Age >= s.MinAge && env.Age <= s.MaxAge && matches(s.program, env) {
			return s.Text
		}
	}
	return ""
}

// DefaultFocus returns the band default for age, or nil when the age has no Focus.
func (b *Bundle) DefaultFocus(age int) *Focus {
	for _, f := range b.Focuses {
		if f.Default && f.InBand(age) {
			return f
		}
	}
	return nil
}

// HasFocusID reports whether any band knows id.
func (b *Bundle) HasFocusID(id string) bool {
	return slices.ContainsFunc(b.Focuses, func(f *Focus) bool { return f.ID == id })
}

func (b *Bundle) loadFocuses(raw []byte, bad func(error)) {
	var file struct {
		Focuses  []*Focus       `yaml:"focuses"`
		Statuses []*FocusStatus `yaml:"statuses"`
	}
	if raw == nil {
		bad(fmt.Errorf("file missing"))
		return
	}
	if err := decode(raw, &file); err != nil {
		bad(err)
		return
	}
	b.Focuses = file.Focuses
	for _, s := range file.Statuses {
		if s == nil || s.Text == "" || s.MinAge < 0 || s.MaxAge < s.MinAge {
			bad(fmt.Errorf("invalid status line"))
			continue
		}
		s.program = compileWorkWhen("status "+s.Text, s.When, bad)
		b.FocusStatuses = append(b.FocusStatuses, s)
	}
	var kept []*Focus
	for _, f := range file.Focuses {
		if f == nil || f.ID == "" || strings.Contains(f.ID, ":") || f.Name == "" {
			bad(fmt.Errorf("invalid Focus %q", idOf(f)))
			continue
		}
		where := fmt.Sprintf("Focus %q (%d–%d)", f.ID, f.MinAge, f.MaxAge)
		if f.MinAge < FirstFocusAge || f.MaxAge < f.MinAge || f.MaxAge > MaxFocusAge {
			bad(fmt.Errorf("%s: band must lie within %d–%d", where, FirstFocusAge, MaxFocusAge))
		}
		f.program = compileWorkWhen(where, f.When, bad)
		for stat, d := range f.Stats {
			if !slices.Contains(Stats, stat) || d == 0 || d < -2 || d > 2 {
				bad(fmt.Errorf("%s: stats.%s must be a writable stat with a delta of ±1 or ±2", where, stat))
			}
		}
		for skill, d := range f.Skills {
			if (skill != JobSkill && !slices.Contains(Skills, skill)) || d == 0 || d < -2 || d > 2 {
				bad(fmt.Errorf("%s: skills.%s must be a Skill or %q with a delta of ±1 or ±2", where, skill, JobSkill))
			}
		}
		if math.IsNaN(f.Money) || math.Abs(f.Money) > 0.2 {
			bad(fmt.Errorf("%s: money must be within ±0.2 of the median income", where))
		}
		if f.Default && (f.When != "" || f.RequiresJob || len(f.Stats)+len(f.Skills) != 0 || f.Money != 0 || f.Hobbies) {
			bad(fmt.Errorf("%s: a default has no condition and no effect", where))
		}
		kept = append(kept, f)
	}
	b.Focuses = kept
	// Per age: exactly one default from the first Focus age, none before; an id is defined at most once.
	for age := 0; age <= MaxFocusAge; age++ {
		defaults := 0
		seen := map[string]bool{}
		for _, f := range kept {
			if !f.InBand(age) {
				continue
			}
			if f.Default {
				defaults++
			}
			if seen[f.ID] {
				bad(fmt.Errorf("Focus %q is defined twice at age %d", f.ID, age))
			}
			seen[f.ID] = true
		}
		if want := b.focusWantsDefault(age); defaults != want {
			bad(fmt.Errorf("age %d has %d default Focus, want %d", age, defaults, want))
		}
	}
	for _, id := range AdultFocusIDs {
		for age := 18; age <= 64; age++ {
			ok := slices.ContainsFunc(kept, func(f *Focus) bool { return f.ID == id && f.InBand(age) && f.When == "" && !f.RequiresJob })
			if !ok {
				bad(fmt.Errorf("adult Focus %q is missing at age %d", id, age))
				break
			}
		}
	}
}

func (b *Bundle) focusWantsDefault(age int) int {
	if age < FirstFocusAge {
		return 0
	}
	return 1
}

func idOf(f *Focus) string {
	if f == nil {
		return ""
	}
	return f.ID
}
