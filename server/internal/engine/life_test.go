package engine_test

import (
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// played accumulates what happened while a Life was lived through the public API.
type played struct {
	years   []engine.Year
	cards   []*engine.Decision
	results []engine.Entry
	log     []string // the action log: choices and Pursuit changes
}

// live lives l, always taking the first option of every card, until it dies or reaches age
// `until`. It stops right after a Choose, so a Pursuit change can follow at l.Year()-1.
func (p *played) live(t *testing.T, l *engine.Life, until int) {
	t.Helper()
	for l.Status() != engine.Dead && l.Age() < until {
		p.years = append(p.years, l.Advance()...)
		if l.Status() == engine.Dead {
			return
		}
		d := l.Pending()
		p.cards = append(p.cards, d)
		res, err := l.Choose(d.Choices[0].ID)
		if err != nil {
			t.Fatal(err)
		}
		p.results = append(p.results, res...)
		p.log = append(p.log, d.Choices[0].ID)
	}
}

// pursue takes up a Pursuit right after the last displayed year.
func (p *played) pursue(t *testing.T, l *engine.Life, main string) error {
	t.Helper()
	year := l.Year() - 1
	if err := l.SetPursuit(year, main, ""); err != nil {
		return err
	}
	p.log = append(p.log, engine.PursuitAction(year, main, ""))
	return nil
}

func eventIDs(p *played) []string {
	var ids []string
	for _, d := range p.cards {
		ids = append(ids, d.EventID)
	}
	return ids
}

// Changing the Pursuit changes which stats and Skills grow and which events can fire; a Pursuit
// the Life cannot take (here by Birth Standing) is rejected.
func TestPursuitShapesTheLife(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	b := engine.Birth{Year: 2000, Territory: "uk"}

	found := false
	gangSeen := false
	for seed := uint64(1); seed <= 60; seed++ {
		daily, gang := &played{}, &played{}
		a, _ := engine.Start(c, seed, b)
		g, _ := engine.Start(c, seed, b)
		daily.live(t, a, 15)
		gang.live(t, g, 15)
		if a.Status() == engine.Dead || g.Status() == engine.Dead {
			continue
		}
		if err := gang.pursue(t, g, "gang"); err != nil {
			t.Fatal(err)
		}
		daily.live(t, a, 40)
		gang.live(t, g, 40)
		if a.Status() == engine.Dead || g.Status() == engine.Dead {
			continue
		}
		found = true

		if main, _ := g.Pursuit(); main != "gang" {
			t.Fatalf("main Pursuit is %q, want gang", main)
		}
		if g.Stats().Underworld <= a.Stats().Underworld || g.Skills()["stealth"] <= a.Skills()["stealth"] {
			t.Fatalf("gang must grow Underworld ties and Stealth: gang %+v %v vs daily %+v %v",
				g.Stats(), g.Skills(), a.Stats(), a.Skills())
		}
		isGang := func(id string) bool { return strings.HasPrefix(id, "gang_") }
		if slices.ContainsFunc(eventIDs(daily), isGang) {
			t.Fatalf("gang cards must fire only for the gang Life: %v", eventIDs(daily))
		}
		gangSeen = gangSeen || slices.ContainsFunc(eventIDs(gang), isGang)
	}
	if !found {
		t.Fatal("no seed survived to age 40 in both Lives")
	}
	if !gangSeen {
		t.Fatal("no gang Life met a gang card")
	}
}

// The cards of the Life's main Pursuit weigh more in the year's draw (life.yml pursuit_weight): the same gang
// Lives meet more gang cards with the boost than without it.
func TestPursuitCardsWeighMore(t *testing.T) {
	t.Parallel()
	withWeight := func(line string) *content.Bundle {
		files := shippedContent(t)
		for name := range milestoneFiles {
			delete(files, name)
		}
		overlay(t, files, "testdata/extra-content")
		life := regexp.MustCompile(`(?m)^pursuit_weight:.*$`).ReplaceAllString(string(files["life.yml"].Data), line)
		files["life.yml"] = &fstest.MapFile{Data: []byte(life)}
		c, err := content.Load(files)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	gangCards := func(c *content.Bundle) (gang, all int) {
		b := engine.Birth{Year: 2000, Territory: "uk"}
		for seed := uint64(1); seed <= 40; seed++ {
			p := &played{}
			l, _ := engine.Start(c, seed, b)
			p.live(t, l, 15)
			if l.Status() == engine.Dead || p.pursue(t, l, "gang") != nil {
				continue
			}
			// A confined Life (prison, service) draws only its own cards, which no weight touches: count the years
			// it lives free, one card at a time.
			for l.Status() != engine.Dead && l.Age() < 45 {
				confined := slices.ContainsFunc(l.Facts(), func(f engine.FactView) bool {
					return f.ID == "in_prison" || f.ID == "in_service"
				})
				before := len(p.cards)
				p.live(t, l, l.Age()+1)
				for _, id := range eventIDs(p)[before:] {
					e := c.Event(id)
					// Only the ordinary weighted draw is boosted: a confined year, a defining or passage card, a planned
					// follow-up, the debt card and the job offer take the year without it (they now come first).
					if confined || e == nil || e.Salience != "" || e.Planned || e.Weight >= 1000 ||
						id == "job_offer" || strings.HasPrefix(id, "loan_") {
						continue
					}
					all++
					// The gang Pursuit's own cards: the boss and kingpin cards of the gang Occupation are not boosted.
					if slices.Contains(e.Pursuits, "gang") {
						gang++
					}
				}
			}
		}
		return gang, all
	}
	offGang, offAll := gangCards(withWeight(""))
	onGang, onAll := gangCards(withWeight("pursuit_weight: { main: 6, secondary: 2 }"))
	if offAll == 0 || onAll == 0 || float64(onGang)/float64(onAll) <= 1.5*float64(offGang)/float64(offAll) {
		t.Fatalf("gang cards with the boost %d/%d, without %d/%d: the boost must raise their share clearly",
			onGang, onAll, offGang, offAll)
	}
}

func TestUnavailablePursuitIsRejected(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	b := engine.Birth{Year: 1860, Territory: "usa"} // the USA before 1865 has an enslaved share
	var slave, free bool
	for seed := uint64(1); seed <= 300 && !(slave && free); seed++ {
		l, _ := engine.Start(c, seed, b)
		std := l.Origin().Standing
		if (std != "slave" || slave) && (std != "free" || free) {
			continue
		}
		p := &played{}
		p.live(t, l, 18)
		if l.Status() == engine.Dead {
			continue
		}
		err := p.pursue(t, l, "study")
		switch std {
		case "slave":
			if err == nil || !strings.Contains(err.Error(), "not available") {
				t.Fatalf("an enslaved Life must be refused formal study, got %v", err)
			}
			if main, _ := l.Pursuit(); main == "study" {
				t.Fatal("a rejected Pursuit must not be applied")
			}
			slave = true
		case "free":
			if err != nil {
				t.Fatalf("a free Life can study: %v", err)
			}
			free = true
		}
	}
	if !slave || !free {
		t.Fatalf("test premise: found an enslaved Life %v and a free Life %v that reached 18", slave, free)
	}
}

// Figures persist across years (age, death, children, loyalty) and through replay; an
// accomplice can betray the Life, which raises Heat.
func TestFiguresPersistAndAccompliceBetrays(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	var betrayed, child, died, loyaltyMoved bool
	var wifeTookSurname, lifeTookSurname bool

	for seed := uint64(1); seed <= 150; seed++ {
		l, _ := engine.Start(c, seed, engine.Birth{Year: 1900 + int(seed%60), Territory: "uk"})
		p := &played{}
		p.live(t, l, 17)
		if l.Status() == engine.Dead {
			continue
		}
		pursuit := "gang"
		if seed%2 == 0 {
			pursuit = "family" // a spouse, then children
		}
		if err := p.pursue(t, l, pursuit); err != nil {
			t.Fatal(err)
		}
		p.live(t, l, 30)
		at30, year30 := l.Figures(), l.Year()
		if year30 < 1970 {
			for _, f := range at30 {
				if f.Role != content.RoleSpouse || !f.Alive || f.Sex == l.Origin().Sex { // a same-sex partner follows no surname custom
					continue
				}
				id := l.Identity()
				if f.Sex == "female" {
					wifeTookSurname = true
					if f.MarriedSurname != id.BirthName.Surname || f.Name != f.BirthName.Given+" "+id.BirthName.Surname {
						t.Fatalf("Figure %q did not take the Life's surname %q", f.Name, id.BirthName.Surname)
					}
				} else {
					lifeTookSurname = true
					if id.MarriedSurname != f.BirthName.Surname || id.Name != id.BirthName.Given+" "+f.BirthName.Surname {
						t.Fatalf("Life %q did not take the Figure's surname %q", id.Name, f.BirthName.Surname)
					}
				}
			}
		}
		p.live(t, l, 55)

		living := 0
		for _, f := range l.Figures() {
			if f.Alive && f.Role != content.RoleOldFriend { // old friends take no place (ADR 0023)
				living++
			}
		}
		if living > c.Life.Figures.Max {
			t.Fatalf("the roster holds more than %d living Figures", c.Life.Figures.Max)
		}
		if l.Status() != engine.Dead {
			for _, f := range l.Figures() {
				for _, old := range at30 {
					if f.ID != old.ID || !f.Alive || !old.Alive {
						continue
					}
					if f.Age-old.Age != l.Year()-year30 {
						t.Fatalf("%s aged %d years in %d", f.Name, f.Age-old.Age, l.Year()-year30)
					}
					loyaltyMoved = loyaltyMoved || f.Loyalty != old.Loyalty
				}
			}
		}

		// Snapshots come with the years in which the roster changed structurally.
		prev := map[int]engine.Figure{}
		for _, y := range p.years {
			for _, f := range y.Figures {
				if old, ok := prev[f.ID]; ok {
					died = died || old.Alive && !f.Alive
					child = child || f.Role == content.RoleChild
					if old.Role == content.RoleAccomplice && f.Role == content.RoleEnemy {
						betrayed = betrayed || heatRose(y)
					}
				}
				prev[f.ID] = f
			}
		}

		if seed%25 == 0 { // the rebuilt Life holds the same people
			r, err := engine.Replay(c, seed, engine.Birth{Year: l.Origin().Year, Territory: "uk"}, p.log)
			if err != nil {
				t.Fatal(err)
			}
			if l.Status() == engine.Dead {
				r.Advance() // a replay stops after the last action; this Life went on to its end
			}
			if !reflect.DeepEqual(r.Figures(), l.Figures()) || r.Stats() != l.Stats() {
				t.Fatalf("seed %d: the replayed Life differs from the lived one", seed)
			}
		}
	}
	if !betrayed || !child || !died || !loyaltyMoved {
		t.Fatalf("the Figure system must show betrayal %v, children %v, deaths %v and loyalty change %v", betrayed, child, died, loyaltyMoved)
	}
	if !wifeTookSurname || !lifeTookSurname {
		t.Fatalf("no historical marriages exercised both surname changes: Figure %v, Life %v", wifeTookSurname, lifeTookSurname)
	}
}

func heatRose(y engine.Year) bool {
	for _, e := range y.Entries {
		if e.EventID != "figure_betrayal" {
			continue
		}
		for _, ef := range e.Effects {
			if ef.Stat == content.StatHeat && ef.Delta > 0 {
				return true
			}
		}
	}
	return false
}

// Every choice shows a qualitative risk, every resolved choice one explanation line, and no exact
// percentage is ever part of what the engine returns.
func TestRiskLabelsAndExplanations(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	labels := []string{engine.RiskLow, engine.RiskMedium, engine.RiskHigh, engine.RiskReckless}
	var cards, because int

	for seed := uint64(1); seed <= 120; seed++ {
		l, _ := engine.Start(c, seed, engine.Birth{Year: 1950, Territory: "usa"})
		p := &played{}
		p.live(t, l, 15)
		if l.Status() != engine.Dead && seed%2 == 0 {
			_ = p.pursue(t, l, "gang")
		}
		p.live(t, l, 70)

		for _, d := range p.cards {
			cards++
			for _, ch := range d.Choices {
				if !slices.Contains(labels, ch.Risk) {
					t.Fatalf("card %s choice %s has risk %q", d.EventID, ch.ID, ch.Risk)
				}
				// A choice with no unfavourable outcome is a low risk; the gang job is a gamble.
				if d.EventID == "gang_job" && (ch.ID == "refuse") != (ch.Risk == engine.RiskLow) {
					t.Fatalf("gang_job %s has risk %q", ch.ID, ch.Risk)
				}
			}
		}
		// After a roll one line says why (docs/game-design.md); a choice with one possible outcome was no roll.
		for _, e := range p.results {
			if strings.Contains(e.Explanation, "%") || strings.Contains(e.Explanation, "\n") {
				t.Fatalf("choice outcome %q needs a one-line explanation without percentages, got %q", e.EventID, e.Explanation)
			}
			if e.Explanation != "" && e.Explanation != c.Life.Explain.Luck {
				because++
			}
		}
	}
	if cards == 0 || because == 0 {
		t.Fatalf("expected cards and at least one explanation from a modifier, got %d cards, %d explained", cards, because)
	}
}

// Deeds are neutral records; at death a Legacy with six axes appears, and infamy counts toward
// the historical mark exactly like fame.
func TestDeedsAndLegacy(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	var deeds, infamous, famous int

	for seed := uint64(1); seed <= 150; seed++ {
		l, _ := engine.Start(c, seed, engine.Birth{Year: 1920, Territory: "uk"})
		p := &played{}
		p.live(t, l, 15)
		if l.Status() != engine.Dead {
			if err := p.pursue(t, l, []string{"gang", "trade", "study"}[seed%3]); err != nil {
				t.Fatal(err)
			}
		}
		if l.Legacy() != nil && l.Status() != engine.Dead {
			t.Fatal("a Legacy exists only once the Life has ended")
		}
		for l.Status() != engine.Dead {
			p.live(t, l, 200)
		}

		lg := l.Legacy()
		if lg == nil {
			t.Fatal("a dead Life must have a Legacy")
		}
		for _, v := range []int{lg.Wealth, lg.Power, lg.Longevity, lg.Happiness, lg.Lineage, lg.HistoricalMark} {
			if v < 0 || v > 100 {
				t.Fatalf("Legacy axis outside [0,100]: %+v", lg)
			}
		}
		st := l.Stats()
		want := max(st.Renown, -st.Renown)
		if lg.HistoricalMark != want || lg.Wealth != st.Wealth || lg.Power != st.Power {
			t.Fatalf("Legacy %+v does not follow the final stats %+v", lg, st)
		}
		switch {
		case st.Renown < 0:
			infamous++
		case st.Renown > 0:
			famous++
		}
		for _, d := range l.Deeds() {
			if !slices.Contains(c.Life.Deeds, d.Kind) {
				t.Fatalf("Deed %q is not a declared Deed", d.Kind)
			}
			deeds++
		}
	}
	if deeds == 0 || infamous == 0 || famous == 0 {
		t.Fatalf("expected Deeds, infamy and fame across the sample Lives: %d, %d, %d", deeds, infamous, famous)
	}
}
