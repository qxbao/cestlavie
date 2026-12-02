package content

import (
	"errors"
	"fmt"
	"slices"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// Skills (0–100), grown by Pursuit and experience. Dark Skills are first-class (design: Life).
var Skills = []string{
	"scholarship", "commerce", "combat", "craft", "persuasion", "deception", "stealth", "spirituality",
}

// Figure roles. Mother, father and child are created by the engine; the others can also be
// added by Pursuits (Meets) and by event outcomes (FigureAdd).
const (
	RoleMother     = "mother"
	RoleFather     = "father"
	RoleSibling    = "sibling"
	RolePartner    = "partner" // a Figure the Life is courting or living with before marriage
	RoleSpouse     = "spouse"
	RoleChild      = "child"
	RoleFriend     = "friend"
	RoleEx         = "ex" // a former partner or spouse (a partnership that ended)
	RoleEnemy      = "enemy"
	RoleAccomplice = "accomplice"
	RolePatron     = "patron"
	// RoleOldFriend is a friend the Life has drifted away from (ADR 0023): kept on the roster, out of the counts.
	RoleOldFriend = "old_friend"
)

// Roles lists every Figure role in a fixed order (also the keys of Env.Alive).
var Roles = []string{
	RoleMother, RoleFather, RoleSibling, RolePartner, RoleSpouse, RoleChild, RoleFriend, RoleEx, RoleEnemy, RoleAccomplice, RolePatron, RoleOldFriend,
}

// addableRoles can be added by content.
var addableRoles = []string{RolePartner, RoleSpouse, RoleFriend, RoleEnemy, RoleAccomplice, RolePatron}

// Growth is what a Pursuit changes every year: stats and Skills.
type Growth struct {
	Stats  map[string]int `yaml:"stats"`
	Skills map[string]int `yaml:"skills"`
}

// Meet is a chance per year of meeting a new Figure through a Pursuit.
type Meet struct {
	Role   string  `yaml:"role"`
	Chance float64 `yaml:"chance"`
}

// Pursuit is a persistent activity of a Life (one main, at most one secondary).
type Pursuit struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	MinAge  int    `yaml:"min_age"`
	MaxAge  int    `yaml:"max_age"`
	When    string `yaml:"when"` // optional expr: Birth Standing, Territory, era…
	Default bool   `yaml:"default"`
	Growth  Growth `yaml:"growth"`
	Meets   []Meet `yaml:"meets"`
	// Summary is the one line of what the Pursuit leads to, Matters the stats and Skills that count, Group
	// the kind it is listed under in the picker; Locked is the reason shown while `when` keeps it shut (the
	// age window gives its own reason). All are player-facing Vietnamese (ui-design §10).
	Summary string `yaml:"summary"`
	Matters string `yaml:"matters"`
	Group   string `yaml:"group"`
	Locked  string `yaml:"locked"`
	// Cloistered: a Life with it as its main Pursuit lives by a temple or a church, and the job board offers it no
	// hired work, legal, grey or dark, other than a step up in a job it already holds (no Occupation is a temple post;
	// playtests 2026-12-01 and 2026-12-03: a monk was offered illegal logging, then poaching).
	Cloistered bool `yaml:"cloistered"`
	program    *vm.Program
}

// Available reports whether the Pursuit can be taken in env (age window and condition).
func (p *Pursuit) Available(env Env) bool {
	if env.Age < p.MinAge || env.Age > p.MaxAge || p.program == nil {
		return env.Age >= p.MinAge && env.Age <= p.MaxAge
	}
	return p.AvailableBoxed(env.Age, env)
}

// AvailableBoxed is Available for a caller that checks many Pursuits against one env and has boxed it once
// (copying the whole Env into an interface for every check was a large share of a bulk run's allocations).
func (p *Pursuit) AvailableBoxed(age int, env any) bool {
	if age < p.MinAge || age > p.MaxAge {
		return false
	}
	if p.program == nil {
		return true
	}
	out, err := run(p.program, env)
	if err != nil {
		return false
	}
	ok, _ := out.(bool)
	return ok
}

// Pursuit looks a Pursuit up by id (nil if unknown).
func (b *Bundle) Pursuit(id string) *Pursuit {
	for _, p := range b.Pursuits {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// DefaultPursuit is the Pursuit every Life starts in and falls back to.
func (b *Bundle) DefaultPursuit() *Pursuit {
	for _, p := range b.Pursuits {
		if p.Default {
			return p
		}
	}
	return nil
}

// Odds is one modifier of an outcome's weight: when the condition holds the weight is multiplied
// by Mult, and Why is the player-facing reason shown after the roll.
type Odds struct {
	When    string  `yaml:"when"`
	Mult    float64 `yaml:"mult"`
	Why     string  `yaml:"why"`
	program *vm.Program
}

// FigureAdd adds a Figure to the roster when an outcome is picked.
type FigureAdd struct {
	Role       string `yaml:"role"`
	Attachment int    `yaml:"attachment"`
	Loyalty    int    `yaml:"loyalty"`
}

// Adjusted returns the outcome's weight after its odds modifiers and the modifiers that applied.
func (o *Outcome) Adjusted(env Env) (float64, []*Odds) {
	w := o.Weight
	var hits []*Odds
	for i := range o.Odds {
		od := &o.Odds[i]
		if od.program != nil {
			out, err := expr.Run(od.program, env)
			if ok, _ := out.(bool); err != nil || !ok {
				continue
			}
		}
		w *= od.Mult
		hits = append(hits, od)
	}
	return w, hits
}

func (b *Bundle) loadPursuits(raw []byte, ok bool, add func(error)) {
	if !ok {
		add(errors.New("file missing"))
		return
	}
	if err := decode(raw, &b.Pursuits); err != nil {
		add(err)
		return
	}
	seen := map[string]bool{}
	defaults := 0
	for _, p := range b.Pursuits {
		bad := func(format string, a ...any) { add(fmt.Errorf("pursuit %q: "+format, append([]any{p.ID}, a...)...)) }
		if p.ID == "" || seen[p.ID] {
			bad("missing or duplicate id")
		}
		seen[p.ID] = true
		if p.Summary == "" || p.Matters == "" || p.Group == "" {
			bad("needs a summary, matters and group")
		}
		if p.When != "" && p.Locked == "" {
			bad("a Pursuit with a `when` needs a `locked` reason")
		}
		if p.MaxAge < p.MinAge || p.MinAge < 0 || p.MaxAge > MaxAge {
			bad("age window [%d,%d] is invalid", p.MinAge, p.MaxAge)
		}
		if p.When != "" {
			prog, err := compileCond(p.When)
			if err != nil {
				bad("when expression %q is invalid: %v", p.When, err)
			}
			for _, err := range b.checkFactRefs("pursuit "+p.ID, p.When) {
				add(err)
			}
			p.program = prog
		}
		if p.Default {
			defaults++
			if p.When != "" || p.MinAge != 0 || p.MaxAge != MaxAge {
				bad("the default Pursuit must always be available (no when, ages 0–%d)", MaxAge)
			}
		}
		for s := range p.Growth.Stats {
			if !validStat(s) {
				bad("growth: unknown stat %q", s)
			}
		}
		for s := range p.Growth.Skills {
			if !slices.Contains(Skills, s) {
				bad("growth: unknown skill %q", s)
			}
		}
		for _, m := range p.Meets {
			if !slices.Contains(addableRoles, m.Role) {
				bad("meets: role %q cannot be added", m.Role)
			}
			if m.Chance < 0 || m.Chance > 1 {
				bad("meets: chance %v is outside [0,1]", m.Chance)
			}
		}
	}
	if defaults != 1 {
		add(fmt.Errorf("exactly one Pursuit must be the default, found %d", defaults))
	}
}

func (b *Bundle) checkOdds(eventID, where string, o *Outcome) []error {
	var errs []error
	for i := range o.Odds {
		od := &o.Odds[i]
		if od.Mult <= 0 {
			errs = append(errs, fmt.Errorf("event %q %s: odds[%d] mult must be > 0", eventID, where, i))
		}
		if od.Why == "" {
			errs = append(errs, fmt.Errorf("event %q %s: odds[%d] needs a why", eventID, where, i))
		}
		if od.When != "" {
			p, err := compileCond(od.When)
			if err != nil {
				errs = append(errs, fmt.Errorf("event %q %s: odds[%d] expression %q is invalid: %v", eventID, where, i, od.When, err))
			}
			od.program = p
			errs = append(errs, b.checkFactRefs(fmt.Sprintf("event %q %s: odds[%d]", eventID, where, i), od.When)...)
		}
	}
	return errs
}

func (b *Bundle) checkFigures(eventID, where string, o *Outcome) []error {
	var errs []error
	for _, f := range o.Figures {
		if f.Role != RoleChild && !slices.Contains(addableRoles, f.Role) {
			errs = append(errs, fmt.Errorf("event %q %s: figure role %q cannot be added", eventID, where, f.Role))
		}
		if f.Attachment < 0 || f.Attachment > 100 || f.Loyalty < 0 || f.Loyalty > 100 {
			errs = append(errs, fmt.Errorf("event %q %s: figure attachment/loyalty must be within [0,100]", eventID, where))
		}
	}
	return errs
}
