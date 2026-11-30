package content

import (
	"fmt"
	"slices"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"
)

// TravelMortal is the one travel right of a rank: crossings into the mortal world. Between Realms a Role holder moves
// only by its rank's Offers (ADR 0022).
const TravelMortal = "mortal"

// TravelRights lists the valid travel rights.
var TravelRights = []string{TravelMortal}

// Rank is one rung of a Role's ladder. A Soul climbs when Promote holds and falls back when Demote holds
// (one rung a year). The top rank is a reign: it has no Promote, and the Role's Reign rules apply.
type Rank struct {
	ID     string   `yaml:"id"`
	Name   string   `yaml:"name"`
	Text   string   `yaml:"text"` // shown when the Soul reaches the rank
	Travel []string `yaml:"travel"`
	// Growth changes Cosmology stats every year the rank is held.
	Growth  map[string]int `yaml:"growth"`
	Promote string         `yaml:"promote"` // expr over Env; empty only at the top
	Demote  string         `yaml:"demote"`  // expr over Env; empty = never falls back
	// Pursuits are extra Realm Pursuits only this rank can take (the reign's way of life).
	Pursuits []RealmPursuit `yaml:"pursuits"`
	// Offers are the rank's own Offers to go to another Realm, keeping the Role (an errand: a Judge summoned to the
	// Heavenly Court). Abide is the top rank's Offer to Abide on the throne (the reign's abide_text is its scene).
	Offers []Move      `yaml:"offers"`
	Abide  *AbideOffer `yaml:"abide"`

	promote, demote *vm.Program
}

// QuestChoice is one option of a quest step; Next is the step it leads to ("" completes the quest).
// In a crossing the quest step's own Next applies and the choice's is ignored.
type QuestChoice struct {
	ID      string         `yaml:"id"`
	Label   string         `yaml:"label"`
	Text    string         `yaml:"text"`    // the outcome line
	Effects map[string]int `yaml:"effects"` // Cosmology stat deltas
	Next    string         `yaml:"next"`
	// Imprint (optional) is an Imprint the answer gives, taken at the next Rebirth Gate (ADR 0030).
	Imprint string `yaml:"imprint"`
}

// QuestStep is one scene of a quest line. A step either offers Choices or is a mortal-world Crossing.
type QuestStep struct {
	CardMeta `yaml:",inline"`
	ID       string        `yaml:"id"`
	Title    string        `yaml:"title"`
	Text     string        `yaml:"text"`
	Choices  []QuestChoice `yaml:"choices"`
	Crossing string        `yaml:"crossing"` // id of a Crossing of the Role
	Next     string        `yaml:"next"`     // after a crossing; "" completes the quest
}

// Quest is a multi-step quest line with persistent state. It starts by itself the first year its Role
// holds one of Ranks (empty = any) and When holds, one quest at a time, and never starts twice.
type Quest struct {
	ID    string      `yaml:"id"`
	Name  string      `yaml:"name"`
	Hint  string      `yaml:"hint"` // how it opens, for the Imprint Book (an Imprint's quest only, ADR 0030)
	Ranks []string    `yaml:"ranks"`
	When  string      `yaml:"when"`
	Steps []QuestStep `yaml:"steps"`

	when *vm.Program
}

// Crossing is a scene of the mortal world, seen at the Territory–year the mortal clock has reached.
// Text and FigureText use {year}, {territory} and {polity}; FigureText also {name} and {age}.
type Crossing struct {
	CardMeta `yaml:",inline"`
	ID       string `yaml:"id"`
	Title    string `yaml:"title"`
	Text     string `yaml:"text"`
	// FigureRoles are the roles of the Life's Figures that may still be alive and are met here; FigureText
	// replaces Text when one is.
	FigureRoles []string      `yaml:"figure_roles"`
	FigureText  string        `yaml:"figure_text"`
	Choices     []QuestChoice `yaml:"choices"`
	// RefusedText is shown when the crossing cannot happen (the mortal world is past the last timeline year).
	RefusedText string `yaml:"refused_text"`
}

// Overthrow is the threat to a reign: every year the condition holds, the chance decides.
type Overthrow struct {
	When    string  `yaml:"when"`
	Chance  float64 `yaml:"chance"`
	Text    string  `yaml:"text"`
	Imprint string  `yaml:"imprint"` // the mark of a forced rebirth after the fall (optional)

	when *vm.Program
}

// Reign is what the top of a ladder means: the Soul leaves it through a Rebirth Gate, by Abiding on the
// throne (an Abide Pursuit of the top rank) or by being overthrown (a forced rebirth).
type Reign struct {
	Text      string    `yaml:"text"` // shown when the top rank is reached
	AbideText string    `yaml:"abide_text"`
	Overthrow Overthrow `yaml:"overthrow"`
}

// Role is an Afterlife Role: an Afterlife Pursuit with a rank ladder, travel rights and quest lines.
type Role struct {
	ID        string `yaml:"id"`
	Cosmology string `yaml:"cosmology"`
	Name      string `yaml:"name"`
	Text      string `yaml:"text"`  // shown on entry
	Realm     string `yaml:"realm"` // the Role's own Realm
	// Entry is an expr over JudgmentEnv (plus realm, the Realm Judgment chose): the first Role of the
	// Cosmology whose Entry holds takes the Soul in.
	Entry     string     `yaml:"entry"`
	Ranks     []Rank     `yaml:"ranks"`
	Quests    []Quest    `yaml:"quests"`
	Crossings []Crossing `yaml:"crossings"`
	Reign     Reign      `yaml:"reign"`

	entry *vm.Program
}

// EndChoice is one way out of the End of the Three Worlds.
type EndChoice struct {
	Label string `yaml:"label"`
	Text  string `yaml:"text"`
}

// EndOfWorlds is the content of the End of the Three Worlds: the line each Life or Afterlife meets, then the scene
// where the Soul crosses the Kalpa or Abides.
type EndOfWorlds struct {
	ID            string `yaml:"id"` // review key: its player-facing text goes through the release gate
	CardMeta      `yaml:",inline"`
	Title         string    `yaml:"title"`
	LifeText      string    `yaml:"life_text"`      // for a Life alive in the last year
	AfterlifeText string    `yaml:"afterlife_text"` // for an Afterlife whose mortal time reaches it
	SceneText     string    `yaml:"scene_text"`     // the scene a Soul present at the end plays
	Cross         EndChoice `yaml:"cross"`          // cross the Kalpa
	Abide         EndChoice `yaml:"abide"`          // use the collapse to Abide or reach Buddhahood
	Imprint       string    `yaml:"imprint"`        // the Imprint crossing gives (Kalpa-crosser)
	Memory        int       `yaml:"memory"`         // the past-life memory a crossing keeps at least (0–100)
}

// Role looks a Role up by id (nil if unknown).
func (a *Afterlife) Role(id string) *Role {
	for _, r := range a.Roles {
		if r.ID == id {
			return r
		}
	}
	return nil
}

// RoleFor returns the first Role of the Cosmology whose Entry holds for env (nil if none).
func (a *Afterlife) RoleFor(cosmology string, env JudgmentEnv) *Role {
	for _, r := range a.Roles {
		if r.Cosmology != cosmology || r.entry == nil {
			continue
		}
		if out, err := expr.Run(r.entry, env); err == nil {
			if ok, _ := out.(bool); ok {
				return r
			}
		}
	}
	return nil
}

// Top reports whether rank i is the top of the ladder.
func (r *Role) Top(i int) bool { return i == len(r.Ranks)-1 }

// Rank looks a rank up by id (nil if unknown).
func (r *Role) Rank(id string) *Rank {
	for i := range r.Ranks {
		if r.Ranks[i].ID == id {
			return &r.Ranks[i]
		}
	}
	return nil
}

// RankIndex returns the position of a rank in the ladder (−1 if unknown).
func (r *Role) RankIndex(id string) int {
	return slices.IndexFunc(r.Ranks, func(k Rank) bool { return k.ID == id })
}

// Quest looks a quest up by id (nil if unknown).
func (r *Role) Quest(id string) *Quest {
	for i := range r.Quests {
		if r.Quests[i].ID == id {
			return &r.Quests[i]
		}
	}
	return nil
}

// Crossing looks a crossing up by id (nil if unknown).
func (r *Role) Crossing(id string) *Crossing {
	for i := range r.Crossings {
		if r.Crossings[i].ID == id {
			return &r.Crossings[i]
		}
	}
	return nil
}

// Step looks a quest step up by id (nil if unknown).
func (q *Quest) Step(id string) *QuestStep {
	for i := range q.Steps {
		if q.Steps[i].ID == id {
			return &q.Steps[i]
		}
	}
	return nil
}

// Can reports whether the rank holds a travel right.
func (k *Rank) Can(right string) bool { return slices.Contains(k.Travel, right) }

// Climbs reports whether the Soul is promoted from this rank in env.
func (k *Rank) Climbs(env Env) bool { return holds(k.promote, env) }

// Falls reports whether the Soul falls back from this rank in env.
func (k *Rank) Falls(env Env) bool { return holds(k.demote, env) }

// Open reports whether the quest may start in env.
func (q *Quest) Open(rank string, env Env) bool {
	if len(q.Ranks) > 0 && !slices.Contains(q.Ranks, rank) {
		return false
	}
	return q.when == nil || holds(q.when, env)
}

// Threatens reports whether the overthrow condition holds in env.
func (o *Overthrow) Threatens(env Env) bool { return o.when == nil || holds(o.when, env) }

func holds(p *vm.Program, env Env) bool {
	if p == nil {
		return false
	}
	out, err := expr.Run(p, env)
	ok, _ := out.(bool)
	return err == nil && ok
}

func (b *Bundle) checkRole(a *Afterlife, r *Role, bad func(error)) {
	f := func(format string, args ...any) {
		bad(fmt.Errorf("role %q: "+format, append([]any{r.ID}, args...)...))
	}
	if r.ID == "" || r.Name == "" || r.Text == "" || strings.Contains(r.ID, ":") {
		f("needs an id (without ':'), a name and a text")
	}
	for _, o := range a.Roles {
		if o != r && o.ID == r.ID {
			f("duplicate id")
		}
	}
	cosmo := a.Cosmology(r.Cosmology)
	if cosmo == nil {
		f("unknown cosmology %q", r.Cosmology)
	}
	if realm := a.Realm(r.Realm); realm == nil || realm.Cosmology != r.Cosmology {
		f("realm %q is not a Realm of the Cosmology %q", r.Realm, r.Cosmology)
	}
	if r.Entry == "" {
		f("needs an entry condition")
	} else {
		prog, err := compileJudgmentCond(r.Entry)
		if err != nil {
			f("entry expression %q is invalid: %v", r.Entry, err)
		}
		r.entry = prog
	}
	b.checkLadder(a, r, cosmo, f)
	b.checkQuests(r, cosmo, f)
	b.checkReign(a, r, f)
}

func (b *Bundle) checkLadder(a *Afterlife, r *Role, cosmo *Cosmology, f func(string, ...any)) {
	if len(r.Ranks) < 2 {
		f("a ladder needs at least 2 ranks")
	}
	seen := map[string]bool{}
	mortal := false
	for i := range r.Ranks {
		k := &r.Ranks[i]
		kf := func(format string, args ...any) { f("rank %q: "+format, append([]any{k.ID}, args...)...) }
		if k.ID == "" || k.Name == "" || k.Text == "" || seen[k.ID] {
			kf("needs a unique id, a name and a text")
		}
		seen[k.ID] = true
		for _, t := range k.Travel {
			if !slices.Contains(TravelRights, t) {
				kf("unknown travel right %q", t)
			}
		}
		mortal = mortal || k.Can(TravelMortal)
		if cosmo != nil {
			for s := range k.Growth {
				if !slices.Contains(cosmo.StatIDs(), s) {
					kf("growth: unknown stat %q", s)
				}
			}
		}
		if r.Top(i) != (k.Promote == "") {
			kf("only the top rank has no promote condition")
		}
		if i == 0 && k.Demote != "" {
			kf("the bottom rank has nowhere to fall to")
		}
		k.promote = compileEnv(k.Promote, func(err error) { kf("promote expression %q is invalid: %v", k.Promote, err) })
		k.demote = compileEnv(k.Demote, func(err error) { kf("demote expression %q is invalid: %v", k.Demote, err) })
		for j := range k.Pursuits {
			p := &k.Pursuits[j]
			pf := func(format string, args ...any) { kf("pursuit %q: "+format, append([]any{p.ID}, args...)...) }
			if p.Default {
				pf("a rank Pursuit cannot be the default")
			}
			if slices.ContainsFunc(a.Realms, func(x *Realm) bool { return x.Pursuit(p.ID) != nil }) {
				pf("duplicate id (a Realm has it)")
			}
			checkPursuit(p, cosmo, pf)
		}
		for j := range k.Offers {
			m := &k.Offers[j]
			checkMove(a, m, cosmo, r.Realm, true, func(format string, args ...any) { kf("offer to %q: "+format, append([]any{m.To}, args...)...) })
		}
		switch o := k.Abide; {
		case o != nil && !r.Top(i):
			kf("only the top rank can Abide")
		case o == nil && r.Top(i):
			kf("the top rank needs the Offer to Abide on the throne (abide)")
		case o != nil:
			if o.Label == "" || o.Every < 0 || o.After < 0 {
				kf("abide needs a label")
			}
			o.program = compileWhen(o.When, func(format string, args ...any) { kf("abide: "+format, args...) })
		}
	}
	if !mortal && len(r.Crossings) > 0 {
		f("has crossings but no rank with the %q travel right", TravelMortal)
	}
}

func (b *Bundle) checkQuests(r *Role, cosmo *Cosmology, f func(string, ...any)) {
	crossing := map[string]bool{}
	for i := range r.Crossings {
		c := &r.Crossings[i]
		cf := func(format string, args ...any) { f("crossing %q: "+format, append([]any{c.ID}, args...)...) }
		if c.ID == "" || c.Title == "" || c.Text == "" || c.RefusedText == "" || crossing[c.ID] {
			cf("needs a unique id, a title, a text and a refused_text")
		}
		crossing[c.ID] = true
		for _, err := range b.checkMeta("card", c.CardMeta) {
			cf("%v", err)
		}
		for _, role := range c.FigureRoles {
			if !slices.Contains(figureRoles, role) {
				cf("unknown figure role %q", role)
			}
		}
		if (len(c.FigureRoles) > 0) != (c.FigureText != "") {
			cf("figure_roles and figure_text go together")
		}
		b.checkChoices(c.Choices, nil, statIn(cosmo), cf)
	}
	for i := range r.Quests {
		for _, rk := range r.Quests[i].Ranks {
			if r.Rank(rk) == nil {
				f("quest %q: broken reference ranks=%q", r.Quests[i].ID, rk)
			}
		}
	}
	b.checkQuestLines(r.Quests, crossing, statIn(cosmo), f)
}

// statIn says whether a quest choice may change a stat of the Cosmology (any stat when it is unknown: that error is
// reported on its own).
func statIn(cosmo *Cosmology) func(string) bool {
	return func(s string) bool { return cosmo == nil || slices.Contains(cosmo.StatIDs(), s) }
}

// checkQuestLines validates quest lines (a Role's or an Imprint's): crossing lists the crossings a step may name,
// stat says which stats a choice may change.
func (b *Bundle) checkQuestLines(qs []Quest, crossing map[string]bool, stat func(string) bool, f func(string, ...any)) {
	for i := range qs {
		q := &qs[i]
		qf := func(format string, args ...any) { f("quest %q: "+format, append([]any{q.ID}, args...)...) }
		if q.ID == "" || q.Name == "" || len(q.Steps) == 0 {
			qf("needs an id, a name and steps")
		}
		if b.questIDs == nil {
			b.questIDs = map[string]bool{}
		}
		if b.questIDs[q.ID] {
			qf("duplicate quest id (quest ids are unique across Roles and Imprints)")
		}
		b.questIDs[q.ID] = true
		q.when = compileEnv(q.When, func(err error) { qf("when expression %q is invalid: %v", q.When, err) })
		steps := map[string]bool{}
		for _, s := range q.Steps {
			if steps[s.ID] {
				qf("duplicate step id %q", s.ID)
			}
			steps[s.ID] = true
		}
		for _, s := range q.Steps {
			sf := func(format string, args ...any) { qf("step %q: "+format, append([]any{s.ID}, args...)...) }
			if s.ID == "" || s.Title == "" || s.Text == "" {
				sf("needs an id, a title and a text")
			}
			for _, err := range b.checkMeta("card", s.CardMeta) {
				sf("%v", err)
			}
			link := func(next string) {
				if next != "" && !steps[next] {
					sf("broken reference next=%q", next)
				}
			}
			switch {
			case s.Crossing != "" && len(s.Choices) > 0:
				sf("must be a crossing or offer choices, not both")
			case s.Crossing != "":
				if !crossing[s.Crossing] {
					sf("broken reference crossing=%q", s.Crossing)
				}
				link(s.Next)
			case len(s.Choices) == 0:
				sf("needs choices or a crossing")
			default:
				b.checkChoices(s.Choices, link, stat, sf)
			}
		}
	}
}

// checkChoices validates quest choices; link (nil for crossings) checks where each one leads.
func (b *Bundle) checkChoices(cs []QuestChoice, link func(string), stat func(string) bool, f func(string, ...any)) {
	if len(cs) == 0 {
		f("needs choices")
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if c.ID == "" || c.Label == "" || c.Text == "" || seen[c.ID] || strings.Contains(c.ID, ":") {
			f("choice %q needs a unique id (without ':'), a label and a text", c.ID)
		}
		seen[c.ID] = true
		if link != nil {
			link(c.Next)
		}
		for s := range c.Effects {
			if !stat(s) {
				f("choice %q: unknown stat %q", c.ID, s)
			}
		}
		if c.Imprint != "" && b.Afterlife.Imprint(c.Imprint) == nil {
			f("choice %q: broken reference imprint=%q", c.ID, c.Imprint)
		}
	}
}

func (b *Bundle) checkReign(a *Afterlife, r *Role, f func(string, ...any)) {
	g := &r.Reign
	if g.Text == "" || g.AbideText == "" || g.Overthrow.Text == "" {
		f("reign needs text, abide_text and overthrow.text")
	}
	o := &g.Overthrow
	if o.Chance < 0 || o.Chance > 1 {
		f("reign: overthrow chance %v is outside [0,1]", o.Chance)
	}
	if o.Imprint != "" && a.Imprint(o.Imprint) == nil {
		f("reign: broken reference imprint=%q", o.Imprint)
	}
	o.when = compileEnv(o.When, func(err error) { f("reign: overthrow when expression %q is invalid: %v", o.When, err) })
}

// compileEnv compiles an optional condition over Env; "" gives nil.
func compileEnv(src string, bad func(error)) *vm.Program {
	if src == "" {
		return nil
	}
	prog, err := compileCond(src)
	if err != nil {
		bad(err)
	}
	return prog
}

// figureRoles are the roles a Life's Figures can have (a crossing may meet any of them).
var figureRoles = Roles
