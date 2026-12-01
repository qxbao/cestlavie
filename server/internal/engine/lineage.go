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
	rng             *rand.Rand
	members         []Figure            // descendants (Generation >= 1), spouse and old enemies
	married         map[int]BirthParent // the father in each descendant's household
	children        map[int]int
	nameSeed        uint64
	worldLine       worldLine
	faith, standing string
	said            struct{ gone, starving bool }
	dirty           bool
	news            []lineageNews // what happened in the year just stepped (told by the ledger)
}

// newLineage takes the descendants and enemies that were alive when the Life ended.
func newLineage(seed uint64, death deathInfo) *lineage {
	ly := &lineage{
		rng: newRand(mix(seed, 0, 9)), nameSeed: seed, faith: death.faith, standing: death.standing, worldLine: death.worldLine,
		married: map[int]BirthParent{}, children: map[int]int{},
	}
	for _, f := range death.figures {
		if !f.Alive || (!f.isHeir() && f.Role != content.RoleEnemy) {
			continue
		}
		g := 0
		if f.Role == content.RoleChild {
			g = 1
		}
		f.ID, f.Generation = len(ly.members)+1, g
		ly.members = append(ly.members, f)
	}
	return ly
}

// step runs one year of the lineage at mortal year `year`: everyone ages and may die (a blessing lowers
// the chance, a haunting raises it), grown members marry and married ones have children.
func (ly *lineage) step(c *content.Bundle, terr *content.Territory, year int) {
	r := &c.Afterlife.Cycle.Lineage
	ty := terr.At(year)
	m := &ty.Mortality
	market := economyAt(terr, year, ly.worldLine).market()
	n := len(ly.members) // children born this year do not age in it
	ly.news = ly.news[:0]
	for i := range n {
		f := &ly.members[i]
		if !f.Alive {
			continue
		}
		f.Age++
		if f.Money > 0 {
			if rank := market.wealthRank(f.Money); rank != f.Wealth {
				f.Wealth, ly.dirty = rank, true
			}
		}
		q := m.Q(f.Age)
		for range abs(f.Blessing) {
			if f.Blessing > 0 {
				q *= r.BlessedMortality
			} else {
				q *= r.HauntedMortality
			}
		}
		dies := ly.rng.Float64() < min(q, 1) // drawn every year, ill or not, so the draws after it stay in step
		if f.IllUntil > 0 {
			dies = year >= f.IllUntil // a last illness begun in the Life ends when it was due
		}
		if dies {
			f.Alive, ly.dirty = false, true
			ly.news = append(ly.news, lineageNews{kind: "died", name: f.Name, blessing: f.Blessing})
			if ly.children[f.ID] > 0 && (f.Money > 0 || len(f.InheritedBusinesses) > 0) {
				ly.transferEstate(f, market)
			}
			continue
		}
		if f.Role != content.RoleChild {
			continue
		}
		father, married := ly.married[f.ID]
		if !married && f.Age >= r.MarryAge[0] && f.Age <= r.MarryAge[1] && ly.rng.Float64() < r.MarryChance {
			father = f.parentAt(year)
			if f.Sex == "female" {
				father = ly.partner(c, terr, year, *f)
				if westernMarriage(terr.ID, year, mix(ly.nameSeed, f.ID, 15)) {
					f.takeSurname(father.Name.Surname, terr.ID)
				}
			}
			ly.married[f.ID], ly.dirty, married = father, true, true
			ly.news = append(ly.news, lineageNews{kind: "married", name: f.Name})
		}
		if married && f.Age >= r.ChildAge[0] && f.Age <= r.ChildAge[1] && ly.children[f.ID] < r.MaxChildren &&
			len(ly.members) < r.MaxMembers && ly.rng.Float64() < min(1, r.ChildChance*(1+0.25*float64(f.Blessing))) {
			ly.children[f.ID]++
			seed := ly.rng.Uint64()
			rng := newRand(seed)
			sex := drawSex(rng, ty.MaleBirthShare)
			faith, standing := namingBackground(newRand(mix(seed, 0, 16)), ty, father.Faith, father.Standing)
			name := c.DrawName(rng, terr.ID, year, sex, faith, standing, father.Name)
			ly.members = append(ly.members, Figure{
				ID: len(ly.members) + 1, Name: name.Display, BirthName: name, Sex: sex, Faith: faith, Standing: standing,
				Role: content.RoleChild, Alive: true,
				Attachment: 70, Loyalty: 80, Generation: f.Generation + 1, paternal: &father,
				lineageParent: f.ID,
			})
			ly.dirty = true
			ly.news = append(ly.news, lineageNews{kind: "born", name: name.Display})
		}
	}
}

// transferEstate moves a descendant's assets to their living children. Without
// a recipient in the simulated lineage the balance stays with the estate.
func (ly *lineage) transferEstate(parent *Figure, market moneyMarket) {
	heirs := 0
	for _, f := range ly.members {
		if f.Alive && f.lineageParent == parent.ID {
			heirs++
		}
	}
	if heirs == 0 {
		return
	}
	share := parent.Money / float64(heirs)
	parent.Money, parent.Wealth = 0, 0
	for i := range ly.members {
		f := &ly.members[i]
		if f.Alive && f.lineageParent == parent.ID {
			f.Money += share
			f.InheritedMoney += share
			for _, stake := range parent.InheritedBusinesses {
				f.inheritBusiness(stake, heirs)
			}
			f.Wealth = market.wealthRank(f.Money)
		}
	}
	parent.InheritedBusinesses = nil
}

func (ly *lineage) partner(c *content.Bundle, terr *content.Territory, year int, member Figure) BirthParent {
	rng := newRand(mix(ly.nameSeed, member.ID, 12))
	birthYear := year - member.Age
	faith, standing := namingBackground(rng, terr.At(birthYear), "", "")
	name := c.DrawName(rng, terr.ID, birthYear, "male", faith, standing, content.PersonName{})
	return BirthParent{Name: name, BirthYear: birthYear, Faith: faith, Standing: standing}
}

// birthFamily selects the household a rebirth into the lineage is born into (ADR 0019). The parent is a
// living descendant at the age of parenthood the simulation itself uses (ChildAge), so a newborn never has
// a parent of 70 or of 12. When no descendant is of that age the Soul is born one generation off: a new
// sibling of the youngest heirs (all of them still children), or a grandchild of the youngest heirs (all of
// them past parenthood). The surname follows the father; the income fifth is the parent's simulated Wealth.
func (ly *lineage) birthFamily(c *content.Bundle, terr *content.Territory, year int) BirthFamily {
	lo, hi := c.Afterlife.Cycle.Lineage.ChildAge[0], c.Afterlife.Cycle.Lineage.ChildAge[1]
	fifth := func(f Figure) int { return min(fifths, f.Wealth/20+1) }
	youngest := -1
	for i, f := range ly.members {
		if !f.Alive || f.Generation < 1 {
			continue
		}
		if f.Age >= lo && f.Age <= hi {
			if f.Sex == "male" {
				return BirthFamily{Father: f.parentAt(year), IncomeFifth: fifth(f)}
			}
			father, married := ly.married[f.ID]
			if !married {
				father = ly.partner(c, terr, year, f)
			}
			return BirthFamily{Mother: f.parentAt(year), Father: father, IncomeFifth: fifth(f)}
		}
		if youngest < 0 || f.Age < ly.members[youngest].Age {
			youngest = i
		}
	}
	if youngest < 0 {
		return BirthFamily{}
	}
	f := ly.members[youngest]
	if f.Age > hi { // a grandchild: a father in the middle of the age of parenthood, a child of the heir
		age := (lo + hi) / 2
		rng := newRand(mix(ly.nameSeed, f.ID, 17))
		name := c.DrawName(rng, terr.ID, year-age, "male", ly.faith, ly.standing, f.BirthName)
		return BirthFamily{Father: BirthParent{Name: name, BirthYear: year - age, Faith: ly.faith, Standing: ly.standing}, IncomeFifth: fifth(f)}
	}
	// A lineage of minors can welcome a new sibling through their paternal family, while that father is still of
	// the age of parenthood.
	if p := f.paternal; p != nil && p.Name.Surname != "" && year-p.BirthYear >= lo && year-p.BirthYear <= hi {
		return BirthFamily{Father: *p, IncomeFifth: fifth(f)}
	}
	rng := newRand(mix(ly.nameSeed, f.ID, 14))
	age := max(lo, min(hi, f.Age+25))
	name := c.DrawName(rng, terr.ID, year-age, "male", ly.faith, ly.standing, f.BirthName)
	return BirthFamily{Father: BirthParent{Name: name, BirthYear: year - age, Faith: ly.faith, Standing: ly.standing}, IncomeFifth: fifth(f)}
}

// yield is the Veneration the living descendants and the surviving spouse give this year, and whether anyone alive
// still remembers the ancestor (the spouse, or a descendant of a generation the yield table covers).
func (ly *lineage) yield(v *content.Veneration, faith string) (gain int, remembered bool, wealth int) {
	for _, f := range ly.members {
		if f.Alive && f.Generation == 0 && f.Role == content.RoleSpouse {
			// A surviving spouse keeps the altar like a child does (2026-11-30 playtest: a childless Soul starved
			// in its first Afterlife year while its widow still lived).
			wealth += f.Wealth
			remembered = true
			if len(v.Yield) > 0 {
				gain += v.Yield[0]
			}
			continue
		}
		if !f.Alive || f.Generation < 1 {
			continue
		}
		wealth += f.Wealth
		if f.Generation > len(v.Yield) {
			continue
		}
		remembered = true
		gain += v.Yield[f.Generation-1]
	}
	pct := 100
	if p, ok := v.FaithPercent[faith]; ok {
		pct = p
	}
	return gain * pct / 100, remembered, wealth
}

// alive returns the living descendants (heirs) and the living old enemies.
func (ly *lineage) alive() (heirs, enemies []Figure) {
	for _, f := range ly.members {
		switch {
		case !f.Alive:
		case f.Role == content.RoleChild:
			heirs = append(heirs, f)
		case f.Role == content.RoleEnemy:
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
	return cloneFigures(a.ly.members)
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

// StarvingText is the living panel's line for a starving Soul of this Cosmology (cycle.veneration).
func (a *Afterlife) StarvingText() string {
	return a.c.Afterlife.Cycle.Veneration.TextsFor(a.cosmo.ID).Panel
}

// lineageYear runs one year of the living world and of the offerings it makes.
func (a *Afterlife) lineageYear(income *AfterlifeIncome) []Entry {
	if a.ly == nil {
		return nil
	}
	cfg := &a.c.Afterlife.Cycle.Veneration
	texts := cfg.TextsFor(a.cosmo.ID)
	a.ly.step(a.c, a.death.terr, a.death.year+a.year)
	gain, remembered, wealth := a.ly.yield(cfg, a.death.faith)
	if m := a.cosmo.Money; m != nil {
		income.Offerings = a.earn(m.OfferingPerWealth, wealth)
	}
	a.stats[content.StatVeneration] = clamp100(a.stats[content.StatVeneration] + gain)
	if a.ly.dirty {
		a.livingDirty, a.ly.dirty = true, false
	}
	out := a.livingLines(gain)
	if !remembered && !a.ly.said.gone {
		a.ly.said.gone = true
		text := texts.Extinct
		if heirs, _ := a.ly.alive(); len(heirs) > 0 {
			text = texts.Forgotten
		}
		out = append(out, Entry{EventID: "lineage_gone", Text: text})
	}
	a.starving = !remembered && a.stats[content.StatVeneration] == 0 && !a.realm.Sustained
	if a.starving {
		if !a.ly.said.starving {
			a.ly.said.starving = true
			out = append(out, Entry{EventID: "starving", Text: texts.Starving})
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

// remit is money burnt back to the living lineage (ADR 0022): every living descendant gains `points` of Wealth (and
// as much of its Money, so the next year's market keeps the rise).
func (a *Afterlife) remit(points int) {
	if a.ly == nil {
		return
	}
	for i := range a.ly.members {
		f := &a.ly.members[i]
		if !f.Alive || f.Generation < 1 {
			continue
		}
		f.Wealth = min(100, f.Wealth+points)
		if f.Money > 0 {
			f.Money *= 1 + float64(points)/100
		}
		a.ly.dirty = true
	}
	a.livingDirty = true
}
