package engine

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// Roles and caps of the people the Afterlife watches.
const (
	maxBlessing  = 3 // a Figure's blessing runs from -maxBlessing (haunted) to +maxBlessing (blessed)
	watchTargets = 3 // Figures a watching scene offers: living descendants first, then one old enemy
)

// lineage is the living world the dead Life left behind: its descendants and old enemies keep being
// simulated, one year per Afterlife year, from their own seeded stream. It never reads the Afterlife's
// stream, so the simulation does not change what an Afterlife draws.
type lineage struct {
	rng      *rand.Rand
	members  []Figure // descendants (Generation >= 1, Role child) and old enemies (Generation 0)
	married  map[int]bool
	children map[int]int
	said     struct{ gone, starving bool }
	dirty    bool
}

// newLineage takes the descendants and enemies that were alive when the Life ended.
func newLineage(seed uint64, death deathInfo) *lineage {
	ly := &lineage{rng: newRand(mix(seed, 0, 9)), married: map[int]bool{}, children: map[int]int{}}
	for _, f := range death.figures {
		if !f.Alive || (f.Role != content.RoleChild && f.Role != content.RoleEnemy) {
			continue
		}
		g := 0
		if f.Role == content.RoleChild {
			g = 1
		}
		ly.members = append(ly.members, Figure{
			ID: len(ly.members) + 1, Name: f.Name, Role: f.Role, Age: f.Age, Alive: true,
			Attachment: f.Attachment, Loyalty: f.Loyalty, Generation: g,
		})
	}
	return ly
}

// step runs one year of the lineage at mortal year `year`: everyone ages and may die (a blessing lowers
// the chance, a haunting raises it), grown members marry and married ones have children.
func (ly *lineage) step(c *content.Bundle, terr *content.Territory, year int) {
	r := &c.Afterlife.Cycle.Lineage
	m := &terr.At(year).Mortality
	n := len(ly.members) // children born this year do not age in it
	for i := range n {
		f := &ly.members[i]
		if !f.Alive {
			continue
		}
		f.Age++
		q := m.Q(f.Age)
		for range abs(f.Blessing) {
			if f.Blessing > 0 {
				q *= r.BlessedMortality
			} else {
				q *= r.HauntedMortality
			}
		}
		if ly.rng.Float64() < min(q, 1) {
			f.Alive, ly.dirty = false, true
			continue
		}
		if f.Role != content.RoleChild {
			continue
		}
		if !ly.married[f.ID] && f.Age >= r.MarryAge[0] && f.Age <= r.MarryAge[1] && ly.rng.Float64() < r.MarryChance {
			ly.married[f.ID], ly.dirty = true, true
		}
		if ly.married[f.ID] && f.Age >= r.ChildAge[0] && f.Age <= r.ChildAge[1] && ly.children[f.ID] < r.MaxChildren &&
			len(ly.members) < r.MaxMembers && ly.rng.Float64() < min(1, r.ChildChance*(1+0.25*float64(f.Blessing))) {
			ly.children[f.ID]++
			names := c.Life.Figures.Names
			ly.members = append(ly.members, Figure{
				ID: len(ly.members) + 1, Name: names[ly.rng.IntN(len(names))], Role: content.RoleChild, Alive: true,
				Attachment: 70, Loyalty: 80, Generation: f.Generation + 1,
			})
			ly.dirty = true
		}
	}
}

// yield is the Veneration the living descendants give this year, and whether anyone alive still remembers
// the ancestor (a descendant of a generation the yield table covers).
func (ly *lineage) yield(v *content.Veneration, faith string) (gain int, remembered bool) {
	for _, f := range ly.members {
		if !f.Alive || f.Generation < 1 || f.Generation > len(v.Yield) {
			continue
		}
		remembered = true
		gain += v.Yield[f.Generation-1]
	}
	pct := 100
	if p, ok := v.FaithPercent[faith]; ok {
		pct = p
	}
	return gain * pct / 100, remembered
}

// alive returns the living descendants (heirs) and the living old enemies.
func (ly *lineage) alive() (heirs, enemies []Figure) {
	for _, f := range ly.members {
		switch {
		case !f.Alive:
		case f.Role == content.RoleChild:
			heirs = append(heirs, f)
		default:
			enemies = append(enemies, f)
		}
	}
	return heirs, enemies
}

// targets are the living Figures a watching scene offers: the closest descendants first, then an old enemy.
func (ly *lineage) targets() []Figure {
	heirs, enemies := ly.alive()
	slices.SortStableFunc(heirs, func(a, b Figure) int { return a.Generation - b.Generation })
	out := heirs[:min(len(heirs), watchTargets-min(len(enemies), 1))]
	if len(enemies) > 0 {
		out = append(out, enemies[0])
	}
	return out
}

func (ly *lineage) byID(id int) *Figure {
	for i := range ly.members {
		if ly.members[i].ID == id {
			return &ly.members[i]
		}
	}
	return nil
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Living returns a copy of the living world the dead Life left: its descendants and old enemies, the
// dead ones included (nil before the lineage exists).
func (a *Afterlife) Living() []Figure {
	if a.ly == nil {
		return nil
	}
	return slices.Clone(a.ly.members)
}

// Heirs counts the living descendants of the dead Life.
func (a *Afterlife) Heirs() int {
	if a.ly == nil {
		return 0
	}
	h, _ := a.ly.alive()
	return len(h)
}

// Veneration is the stock of offerings the dead hold, 0–100.
func (a *Afterlife) Veneration() int { return a.stats[content.StatVeneration] }

// Starving reports whether the Soul goes hungry: nobody remembers it and its stock is empty.
func (a *Afterlife) Starving() bool { return a.starving }

// lineageYear runs one year of the living world and of the offerings it makes.
func (a *Afterlife) lineageYear() []Entry {
	if a.ly == nil {
		return nil
	}
	cfg := &a.c.Afterlife.Cycle.Veneration
	a.ly.step(a.c, a.death.terr, a.death.year+a.year)
	gain, remembered := a.ly.yield(cfg, a.death.faith)
	a.stats[content.StatVeneration] = clamp100(a.stats[content.StatVeneration] + gain)
	if a.ly.dirty {
		a.livingDirty, a.ly.dirty = true, false
	}
	var out []Entry
	if !remembered && !a.ly.said.gone {
		a.ly.said.gone = true
		text := cfg.Extinct
		if heirs, _ := a.ly.alive(); len(heirs) > 0 {
			text = cfg.Forgotten
		}
		out = append(out, Entry{EventID: "lineage_gone", Text: text})
	}
	a.starving = !remembered && a.stats[content.StatVeneration] == 0
	if a.starving {
		if !a.ly.said.starving {
			a.ly.said.starving = true
			out = append(out, Entry{EventID: "starving", Text: cfg.Starving})
		}
		if a.year%cfg.StarveEvery == 0 && cfg.StarveDrain > 0 {
			a.apply(a.cosmo.Vital, -cfg.StarveDrain)
		}
	}
	return out
}

// watchPursuit is the Realm Pursuit of watching the living; every Soul sees it, available while there is
// Veneration to spend and someone alive to spend it on.
func (a *Afterlife) watchPursuit() *content.RealmPursuit {
	return &content.RealmPursuit{ID: content.WatchPursuit, Name: a.c.Afterlife.Cycle.Watch.Name}
}

// canWatch reports whether the Soul can watch the living now.
func (a *Afterlife) canWatch() bool {
	if a.ly == nil || a.MortalYear() > a.c.World.To {
		return false
	}
	w := &a.c.Afterlife.Cycle.Watch
	return a.Veneration() >= min(w.Bless.Cost, w.Haunt.Cost) && len(a.ly.targets()) > 0
}

// watchCard raises the scene of watching the living when the Soul has taken that Pursuit: every Interval
// years it looks down on the mortal world and may bless or haunt a living Figure, which costs Veneration.
func (a *Afterlife) watchCard(y *Year, main *content.RealmPursuit) bool {
	w := &a.c.Afterlife.Cycle.Watch
	if main.ID != content.WatchPursuit || a.year%w.Interval != 0 || !a.canWatch() {
		return false
	}
	targets := a.ly.targets()
	m := a.Mortal()
	m.Figure = &targets[0]
	d := &Decision{EventID: "watch", Title: w.Title, Text: w.Text, Scene: SceneCrossing, Mortal: &m,
		Picture: a.crossingPicture(m, w.Scene)}
	qp := &questPending{decision: d}
	name := func(f Figure) string { return f.Name }
	for _, t := range targets {
		for _, k := range []struct {
			prefix string
			ans    *content.WatchAnswer
		}{{content.ChoiceWatchBless, &w.Bless}, {content.ChoiceWatchHaunt, &w.Haunt}} {
			if a.Veneration() < k.ans.Cost {
				continue
			}
			id := fmt.Sprintf("%s:%d", k.prefix, t.ID)
			qp.watch = append(qp.watch, id)
			d.Choices = append(d.Choices, ChoiceOption{ID: id, Label: strings.ReplaceAll(k.ans.Label, "{name}", name(t))})
		}
	}
	d.Choices = append(d.Choices, ChoiceOption{ID: content.ChoiceWatchAway, Label: w.Away})
	a.qp, a.status = qp, Deciding
	y.Decision = d
	a.seal(y)
	a.cur = y
	return true
}

// chooseWatch answers the watching scene: a blessing or a haunting spends Veneration and marks the Figure.
func (a *Afterlife) chooseWatch(id string) ([]Entry, error) {
	w := &a.c.Afterlife.Cycle.Watch
	qp := a.qp
	e := Entry{EventID: "watch", Title: w.Title}
	switch {
	case id == content.ChoiceWatchAway:
		e.Text = w.AwayText
	case slices.Contains(qp.watch, id):
		kind, fid, _ := strings.Cut(id, ":")
		n, err := strconv.Atoi(fid)
		if err != nil {
			return nil, fmt.Errorf("choice %q is not a Figure", id)
		}
		f := a.ly.byID(n)
		ans, step := &w.Bless, 1
		if kind == content.ChoiceWatchHaunt {
			ans, step = &w.Haunt, -1
		}
		if f == nil || !f.Alive || a.Veneration() < ans.Cost {
			return nil, fmt.Errorf("choice %q cannot be taken now", id)
		}
		a.stats[content.StatVeneration] -= ans.Cost
		f.Blessing = max(-maxBlessing, min(maxBlessing, f.Blessing+step))
		a.livingDirty = true
		e.Text = strings.ReplaceAll(ans.Text, "{name}", f.Name)
		e.Effects = []Effect{{Stat: content.StatVeneration, Delta: -ans.Cost}}
	default:
		return nil, fmt.Errorf("choice %q does not belong to %q", id, qp.decision.EventID)
	}
	a.qp, a.cur = nil, nil
	a.status = Running
	return []Entry{e}, nil
}
