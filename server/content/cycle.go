package content

import (
	"fmt"
	"slices"
	"strings"
)

// Ids fixed by the engine for the pieces of the Cycle & Souls phase.
const (
	WatchPursuit     = "watch_living" // the Realm Pursuit that spends Veneration on the living
	StatVeneration   = "veneration"   // the Afterlife stat holding the Veneration stock (0–100)
	LineageGateID    = "lineage"      // the Rebirth Gate option into one's own lineage
	ChoiceWatchAway  = "watch_away"   // the watching scene answer that spends nothing
	ChoiceWatchBless = "bless"        // prefix of a blessing answer: "bless:<figure id>"
	ChoiceWatchHaunt = "haunt"        // prefix of a haunting answer: "haunt:<figure id>"
)

// Cycle is the declarative content of the Cycle & Souls phase: how a lineage lives on while its
// ancestor is in the Afterlife, what its offerings are worth, what watching the living costs and how
// the Rebirth Gate offers one's own lineage. Player-facing lines are Vietnamese.
type Cycle struct {
	Veneration Veneration  `yaml:"veneration"`
	Lineage    LineageRule `yaml:"lineage"`
	Watch      Watch       `yaml:"watch"`
	Rebirth    LineageGate `yaml:"rebirth"`
	Familiar   Familiar    `yaml:"familiar"`
	// Ledger configures the Afterlife's Moment stream and system lines (all optional).
	Ledger AfterlifeLedger `yaml:"ledger"`
}

// Veneration is the resource the living lineage feeds the dead with.
type Veneration struct {
	Name string `yaml:"name"` // the display name of the stat (Phụng tự)
	// Yield is the Veneration a living descendant gives each Afterlife year, by generation (children,
	// grandchildren, …); later generations are forgotten and give nothing.
	Yield []int `yaml:"yield"`
	// FaithPercent scales the yield by the Faith of the Life (worship, prayers, masses); absent = 100.
	FaithPercent map[string]int `yaml:"faith_percent"`
	// StarveDrain is taken from the Cosmology's vital stat every StarveEvery years while the Soul starves
	// (no living, remembering descendant and an empty stock).
	StarveDrain int `yaml:"starve_drain"`
	StarveEvery int `yaml:"starve_every"`
	// Texts: Extinct and Forgotten are shown once, when the lineage dies out or is forgotten; Starving
	// when the Soul starts to starve.
	// Panel is the line of the living panel while the Soul starves. Cosmologies overrides any of the four lines for
	// the Souls of one Cosmology, whose rites are not the ancestor worship of the defaults (a Cosmology that is not
	// loaded, as in a test sandbox, leaves its lines unused).
	VenerationTexts `yaml:",inline"`
	Cosmologies     map[string]VenerationTexts `yaml:"cosmologies"`
}

// VenerationTexts are the lines about a Soul's remembrance by the living.
type VenerationTexts struct {
	Extinct   string `yaml:"extinct"`
	Forgotten string `yaml:"forgotten"`
	Starving  string `yaml:"starving"`
	Panel     string `yaml:"panel"`
}

// TextsFor gives the lines for a Soul of the Cosmology: its own where it has them, the defaults otherwise.
func (v *Veneration) TextsFor(cosmology string) VenerationTexts {
	t, o := v.VenerationTexts, v.Cosmologies[cosmology]
	for _, p := range []struct {
		to   *string
		from string
	}{{&t.Extinct, o.Extinct}, {&t.Forgotten, o.Forgotten}, {&t.Starving, o.Starving}, {&t.Panel, o.Panel}} {
		if p.from != "" {
			*p.to = p.from
		}
	}
	return t
}

// LineageRule drives the background simulation of the descendants of an ended Life.
type LineageRule struct {
	MarryAge    [2]int  `yaml:"marry_age"`
	MarryChance float64 `yaml:"marry_chance"` // yearly, inside MarryAge
	ChildAge    [2]int  `yaml:"child_age"`
	ChildChance float64 `yaml:"child_chance"` // yearly, a married member inside ChildAge
	MaxChildren int     `yaml:"max_children"`
	MaxMembers  int     `yaml:"max_members"` // the whole lineage is capped, so the simulation stays small
	// BlessedMortality and HauntedMortality scale a member's yearly chance of dying for each step of
	// blessing or haunting (a blessing of 2 scales it twice).
	BlessedMortality float64 `yaml:"blessed_mortality"`
	HauntedMortality float64 `yaml:"haunted_mortality"`
}

// WatchAnswer is one way of watching the living: Cost Veneration buys the effect.
type WatchAnswer struct {
	Cost  int    `yaml:"cost"`
	Label string `yaml:"label"` // {name} is the Figure
	Text  string `yaml:"text"`  // the outcome line, {name} is the Figure
}

// Watch is the Pursuit of watching the living: every Interval years it raises a scene of the mortal world.
type Watch struct {
	Name     string      `yaml:"name"`    // the display name of the Pursuit
	Group    string      `yaml:"group"`   // the picker group it is listed under
	Summary  string      `yaml:"summary"` // one line: what it leads to
	Locked   string      `yaml:"locked"`  // why it is shut while there is nothing to spend or nobody to watch
	Interval int         `yaml:"interval"`
	Title    string      `yaml:"title"`
	Text     string      `yaml:"text"`
	Bless    WatchAnswer `yaml:"bless"`
	Haunt    WatchAnswer `yaml:"haunt"`
	Away     string      `yaml:"away"` // label of the answer that spends nothing
	AwayText string      `yaml:"away_text"`
	Scene    []string    `yaml:"scene"`
}

// Familiar says how rare a familiar-Soul Anomaly is: a Life of a player with another Soul has one with this
// chance, at an age drawn within Age; the familiar-Soul cards (condition `familiar`) can only fire that year.
type Familiar struct {
	Chance float64 `yaml:"chance"`
	Age    [2]int  `yaml:"age"`
}

// LineageGate is the Rebirth Gate option into the player's own lineage. Chance is the chance, at each
// Gate, that it is offered when there is a lineage to be born into.
type LineageGate struct {
	Chance float64    `yaml:"chance"`
	Option GateOption `yaml:"option"`
}

func (b *Bundle) checkCycle(a *Afterlife, bad func(error)) {
	c := &a.Cycle
	f := func(format string, args ...any) { bad(fmt.Errorf("cycle: "+format, args...)) }
	v := c.Veneration
	if v.Name == "" || v.Extinct == "" || v.Forgotten == "" || v.Starving == "" || v.Panel == "" {
		f("veneration needs a name and the extinct, forgotten, starving and panel texts")
	}
	if len(v.Yield) == 0 || v.StarveDrain < 0 || v.StarveEvery < 1 {
		f("veneration needs a yield per generation and a starve_every of at least 1")
	}
	for faith := range v.FaithPercent {
		if !slices.Contains(FaithIDs, faith) || faith == "none" || v.FaithPercent[faith] < 0 {
			f("veneration faith_percent: %q is not a Faith with a non-negative percent", faith)
		}
	}
	l := c.Lineage
	if l.MarryAge[0] > l.MarryAge[1] || l.ChildAge[0] > l.ChildAge[1] || l.MaxChildren < 1 || l.MaxMembers < 4 {
		f("lineage needs ascending age ranges, max_children >= 1 and max_members >= 4")
	}
	if l.MarryChance < 0 || l.MarryChance > 1 || l.ChildChance < 0 || l.ChildChance > 1 ||
		l.BlessedMortality <= 0 || l.BlessedMortality > 1 || l.HauntedMortality < 1 {
		f("lineage chances must be 0–1, blessed_mortality in (0,1] and haunted_mortality >= 1")
	}
	b.checkAfterlifeLedger(&c.Ledger, bad)
	w := c.Watch
	if w.Name == "" || w.Group == "" || w.Summary == "" || w.Locked == "" || w.Title == "" || w.Text == "" || w.Away == "" || w.AwayText == "" || w.Interval < 1 {
		f("watch needs a name, group, summary, locked reason, title, text, away answer and an interval of at least 1")
	}
	for _, ans := range []WatchAnswer{w.Bless, w.Haunt} {
		if ans.Cost < 1 || ans.Cost > 100 || !strings.Contains(ans.Label, "{name}") || !strings.Contains(ans.Text, "{name}") {
			f("watch bless and haunt need a cost of 1–100 and a label and text that name the Figure with {name}")
		}
	}
	for _, err := range b.checkSceneTags("cycle watch", w.Scene) {
		bad(err)
	}
	if fm := c.Familiar; fm.Chance < 0 || fm.Chance > 1 || fm.Age[0] < 1 || fm.Age[0] > fm.Age[1] {
		f("familiar needs a chance of 0–1 and an ascending age range from 1")
	}
	g := c.Rebirth
	o := &g.Option
	if g.Chance < 0 || g.Chance > 1 || o.ID != LineageGateID || o.Label == "" || o.CostText == "" {
		f("rebirth needs a chance of 0–1 and an option with id %q, a label and a stated cost", LineageGateID)
	}
	if o.Imprint != "" && a.Imprint(o.Imprint) == nil {
		f("rebirth option: broken reference imprint=%q", o.Imprint)
	}
	if o.When != "" {
		f("rebirth option takes no `when`: the lineage decides")
	}
	if o.Years[0] > o.Years[1] || o.Years[0] < b.World.From || o.Years[1] > b.World.To {
		f("rebirth option years %v must be an ascending range within %d–%d", o.Years, b.World.From, b.World.To)
	}
}
