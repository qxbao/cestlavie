package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// The sample Role (content/afterlife/roles.yml) is entered from the Realm of the shadows. These helpers walk a
// Soul up its ladder through the public API only.
const roleSeed = 3

var roleBirth = engine.Birth{Year: 1900, Territory: "uk"}

// intoAfterlife plays a Life to its end, through Judgment, and into the Afterlife.
func intoAfterlife(t *testing.T, c *content.Bundle) *driver {
	t.Helper()
	d := playToJudgment(t, c, roleSeed, roleBirth)
	if v := d.s.Verdict(); v.Role != "underworld_service" || v.Realm != "shadow" {
		t.Fatalf("this seed must be judged into the shadows and take up the Role: %+v", v)
	}
	d.choose(engine.ChoiceContinue)
	return d
}

// rank returns the id of the rank the Soul holds ("" without a Role).
func (d *driver) rank() string {
	if r := d.s.Afterlife().Role(); r != nil {
		return r.Rank
	}
	return ""
}

// tickUntil plays Afterlife years in the given Pursuit until done reports true (at most 200 years).
func (d *driver) tickUntil(main string, done func() bool) {
	d.t.Helper()
	for i := 0; i < 200 && d.s.Stage() == engine.StageAfterlife && !done(); i++ {
		d.tick(main, 1)
	}
	if !done() {
		d.t.Fatalf("the condition was never met (stage %s)", d.s.Stage())
	}
}

// toRank walks a Soul in the shadows up to a rank: the shadows' own Pursuit while the ghost earns merit, then
// the Realm of bliss, where teaching earns it fastest.
func (d *driver) toRank(rank string) {
	d.t.Helper()
	d.tickUntil("shadow_wander", func() bool { return d.rank() != "ghost" })
	if rank == "clerk" {
		return
	}
	d.tickUntil("shadow_wander", func() bool { return d.s.Afterlife().Stats()["merit"] >= 50 })
	for p := d.s.Pending(); p != nil; p = d.s.Pending() { // a quest card first
		d.choose(d.pick(p))
	}
	d.hop("blessed")
	d.tickUntil("blessed_teach", func() bool { return d.rank() == rank })
}

// A Soul judged into the shadows takes up the Role; merit promotes it from ghost to clerk, a second death
// threat demotes it again, and the quest line that opens for the clerk keeps its state through a replay.
func TestRoleLadderQuestAndReplay(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	d := intoAfterlife(t, c)
	a := d.s.Afterlife()
	if r := a.Role(); r == nil || r.Rank != "ghost" || r.RankNo != 1 || r.Ranks != 3 {
		t.Fatalf("the Soul must start at the bottom of a three-rank ladder: %+v", r)
	}

	// Promotion: the clerk's rank is earned at 40 merit (roles.yml), not before.
	d.tickUntil("shadow_wander", func() bool { return d.rank() != "ghost" })
	if r := a.Role(); r.Rank != "clerk" || a.Stats()["merit"] < 40 {
		t.Fatalf("promotion needs 40 merit: %+v, merit %d", r, a.Stats()["merit"])
	}

	// The quest line opens for the clerk: a step, then the crossing, then the report.
	d.tickUntil("shadow_wander", func() bool { p := d.s.Pending(); return p != nil && p.Scene == engine.SceneCrossing })
	deathYear, elapsed := d.s.Life().Year(), a.Year()
	p := d.s.Pending()
	if m := p.Mortal; m == nil || m.Year != deathYear+elapsed || m.Territory != d.s.Life().Origin().Territory || m.TerritoryName == "" || m.PolityName == "" {
		t.Fatalf("the crossing must be in the death year %d + %d years, in the Territory of the Life: %+v", deathYear, elapsed, p.Mortal)
	}
	if f := p.Mortal.Figure; f == nil {
		t.Fatalf("this seed's Life left Figures who are alive in the mortal world: %+v", p.Mortal)
	} else {
		at := slices.IndexFunc(d.s.Life().Figures(), func(g engine.Figure) bool { return g.ID == f.ID })
		if g := d.s.Life().Figures()[at]; !f.Alive || f.Age != g.Age+elapsed {
			t.Fatalf("the Figure must be %d years older than at death (%d): %+v", elapsed, g.Age, f)
		}
	}
	if q := a.Quests(); len(q) != 1 || q[0].State != engine.QuestActive || len(q[0].Played) != 1 {
		t.Fatalf("the quest must be active with its first step played: %+v", q)
	}
	d.tickUntil("shadow_wander", func() bool { q := a.Quests(); return q[0].State == engine.QuestDone })
	if q := a.Quests(); len(q[0].Played) != 3 {
		t.Fatalf("a done quest has played all three steps: %+v", q)
	}

	// The log rebuilds the Role, the rank and the quest log exactly.
	r, err := engine.ReplaySoul(c, roleSeed, engine.Birth{Year: d.s.Life().Origin().Year, Territory: roleBirth.Territory}, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Afterlife(); !reflect.DeepEqual(got.Quests(), a.Quests()) || !reflect.DeepEqual(got.Role(), a.Role()) || got.Year() != a.Year() {
		t.Fatalf("replay must keep the Role and the quest state:\n%+v %+v\n%+v %+v", got.Role(), got.Quests(), a.Role(), a.Quests())
	}

	// Demotion: wasting away in the Realm of torment (travel is a right of the clerk) drops the Soul a rank.
	d.toTorment()
	d.tickUntil("torment_endure", func() bool { return d.rank() == "ghost" })
	if e := a.Stats()["essence"]; e >= 30 {
		t.Fatalf("a clerk falls back below 30 essence (roles.yml), not at %d", e)
	}
}

// The End of the Three Worlds comes to an Afterlife whose mortal time reaches the last timeline year (moving the
// year moves the event) and ends it: the Soul goes on to the End scene, so no crossing is ever played past that year.
func TestCrossingRefusedPastTheLastYear(t *testing.T) {
	t.Parallel()
	c := loadSandbox(t)
	d := intoAfterlife(t, c)
	a := d.s.Afterlife()
	c.World.To = d.s.Life().Year() + 3 // the timeline ends three mortal years after the Soul died

	var ends []int // Afterlife years in which the End happened
	for i := 0; i < 20 && d.s.Stage() == engine.StageAfterlife; i++ {
		for _, y := range d.s.Advance() {
			for _, e := range y.Entries {
				if e.EventID == engine.EndOfWorldsEvent {
					ends = append(ends, y.Year)
				}
			}
		}
		if d.s.Stage() != engine.StageAfterlife {
			break
		}
		if p := d.s.Pending(); p != nil {
			if p.Scene == engine.SceneCrossing {
				t.Fatalf("no crossing past the last year: %+v", p)
			}
			d.choose(d.pick(p))
		}
	}
	if !slices.Equal(ends, []int{3}) {
		t.Fatalf("the End of the Three Worlds must come in the third Afterlife year, got %v", ends)
	}
	if d.s.Stage() != engine.StageEnd {
		t.Fatalf("the Afterlife ends at the End of the Three Worlds: the Soul is at the End scene, got stage %s", d.s.Stage())
	}
	_ = a
}

// A Life alive in the last timeline year meets the End of the Three Worlds in that year, wherever the last
// year is.
func TestEndOfTheThreeWorldsFindsALife(t *testing.T) {
	t.Parallel()
	for _, last := range []int{2075, 2073} {
		c := loadSandbox(t)
		c.World.To = last
		l, err := engine.Start(c, 3, engine.Birth{Year: last - 4, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		var found []int
		for l.Status() != engine.Dead {
			for _, y := range l.Advance() {
				for _, e := range y.Entries {
					if e.EventID == engine.EndOfWorldsEvent {
						if !y.Died || y.DeathCause != "end_of_worlds" || !slices.ContainsFunc(y.Entries, func(entry engine.Entry) bool {
							return entry.EventID == "death" && entry.Text == l.DeathLine() && entry.Text != ""
						}) {
							t.Fatalf("the End in %d must record a death and its cause, got %+v", y.Year, y.Entries)
						}
						found = append(found, y.Year)
					}
				}
			}
			if p := l.Pending(); p != nil {
				if _, err := l.Choose(p.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !slices.Equal(found, []int{last}) {
			t.Fatalf("a Life alive in %d must meet the End once in that year, got %v", last, found)
		}
	}
}

// At the top of the ladder the Soul reigns, and the reign ends by the Rebirth Gate, by Abiding on the
// throne, or by an overthrow, which is a forced rebirth.
func TestReignEnds(t *testing.T) {
	t.Parallel()
	reign := func(t *testing.T) *driver {
		d := intoAfterlife(t, loadSandbox(t))
		d.toRank("yama")
		if r := d.s.Afterlife().Role(); !r.Reigning || r.RankNo != r.Ranks {
			t.Fatalf("the top rank is a reign: %+v", r)
		}
		return d
	}
	t.Run("rebirth gate", func(t *testing.T) {
		d := reign(t)
		d.openGate()
		if g := d.s.Gate(); g == nil || g.Forced {
			t.Fatalf("a ruler may leave through a chosen Gate: %+v", g)
		}
	})
	t.Run("abiding", func(t *testing.T) {
		d := reign(t)
		d.goal = "abide" // accept the throne's Offer to Abide when it comes
		d.until(engine.StageAbiding)
		if d.s.Pending() != nil || d.s.Afterlife().Status() != engine.Abiding {
			t.Fatalf("an Abiding Soul has left the Cycle: %+v", d.s.Pending())
		}
		if _, err := d.s.Choose("anything"); err == nil {
			t.Fatal("nothing is left to choose")
		}
	})
	t.Run("overthrow", func(t *testing.T) {
		d := reign(t)
		d.tickUntil("reign_feast", func() bool { return d.s.Stage() != engine.StageAfterlife })
		g := d.s.Gate()
		if g == nil || !g.Forced || len(g.Options) != 1 {
			t.Fatalf("an overthrown ruler is sent to a forced Gate: %+v", g)
		}
		d.choose(g.Options[0].ID)
		var scar, shattered bool
		for _, h := range d.s.Imprints() {
			scar, shattered = scar || h.ID == "scar", shattered || h.ID == "shattered"
		}
		if d.s.Stage() != engine.StageLife || !scar || shattered {
			t.Fatalf("the fall leaves the Role's own mark, not a shattered soul: %+v", d.s.Imprints())
		}
	})
}
