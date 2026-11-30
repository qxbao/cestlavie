// Loại đầu vào: Life that ends with living child Figures (a lineage left behind), Life that ends with no child at all (extinct lineage), long Afterlife stretch (80 Afterlife years, decades of mortal years), several Souls of one player played one after another in the same process, replay of a Soul from its action log through Life → Afterlife (→ Gate → next Life)

package engine_test

// Black-box probe for phase 5a (Cycle & Souls). It only goes through the public engine API
// (StartSoul / Advance / AdvanceToDecision / Choose / ReplaySoul and the read-only views) and
// content.Load. It does not name any new API of the phase: it checks that whatever the background
// lineage simulation and the cross-Soul inputs do, a Soul stays a pure function of
// (seed, birth, content, action log) — "replay stays exact" — for the lineage shapes the request names
// (descendants left alive, an extinct lineage), and that playing another Soul of the same player
// first does not leak into it (other Souls' data may only enter as recorded input).

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func csLoad(t *testing.T) *content.Bundle {
	t.Helper()
	c, err := content.Load(shippedFS())
	if err != nil {
		t.Fatalf("content must load: %v", err)
	}
	return c
}

// csSnapshot is everything a player can see of a Soul at one moment.
type csSnapshot struct {
	Stage     engine.Stage
	Lives     int
	Memory    int
	Imprints  []engine.HeldImprint
	Pending   *engine.Decision
	LifeYear  int
	LifeStats engine.Stats
	LifeFigs  []engine.Figure
	After     *csAfter
}

type csAfter struct {
	Year     int
	Realm    string
	Stats    map[string]int
	Figures  []engine.Figure
	Pursuits []engine.PursuitInfo
	Mortal   engine.MortalView
	Role     *engine.RoleView
}

func csSnap(s *engine.Soul) csSnapshot {
	sn := csSnapshot{Stage: s.Stage(), Lives: s.Lives(), Memory: s.Memory(), Imprints: s.Imprints(), Pending: s.Pending()}
	if l := s.Life(); l != nil {
		sn.LifeYear, sn.LifeStats, sn.LifeFigs = l.Year(), l.Stats(), l.Figures()
	}
	if a := s.Afterlife(); a != nil {
		sn.After = &csAfter{
			Year: a.Year(), Realm: a.Realm().ID, Stats: a.Stats(), Figures: a.Figures(),
			Pursuits: a.Pursuits(), Mortal: a.Mortal(), Role: a.Role(),
		}
	}
	return sn
}

func csJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// csPlay plays a Soul from its first Life. It takes the first option of every card except that it
// keeps the Faith (never confirms atheism, which would dissolve the Soul) and leaves a chosen Rebirth
// Gate unused (stay) so the Afterlife keeps running; with family set, an adult Life switches to the
// family Pursuit (the one that marries and has children). It stops at the first decision once
// afterYears Afterlife years have passed or maxActions answers were given, or when the Soul closes.
// It returns the action log, every Year the player was shown, the final snapshot and the roster the
// first Life ended with.
func csPlay(t *testing.T, c *content.Bundle, seed uint64, family bool, afterYears, maxActions int) (log []string, years []engine.Year, end csSnapshot, lifeEnd []engine.Figure) {
	t.Helper()
	s, err := engine.StartSoul(c, seed, engine.Birth{})
	if err != nil {
		t.Fatalf("StartSoul(%d): %v", seed, err)
	}
	for range 20000 {
		d := s.Pending()
		if d == nil {
			if l := s.Life(); family && s.Stage() == engine.StageLife && l.Age() >= 18 && csWantsFamily(l) {
				year := l.Year()
				if err := s.SetPursuit(year, "family", ""); err != nil {
					t.Fatalf("seed %d: SetPursuit(family): %v", seed, err)
				}
				log = append(log, engine.PursuitAction(year, "family", ""))
				continue
			}
			ys := s.Advance()
			years = append(years, ys...)
			if len(ys) == 0 && s.Pending() == nil {
				break // the Soul closed (Dissolution, Abiding)
			}
			continue
		}
		if len(d.Choices) == 0 {
			break
		}
		if s.Stage() == engine.StageJudgment && lifeEnd == nil {
			lifeEnd = s.Life().Figures()
		}
		if a := s.Afterlife(); len(log) >= maxActions || (a != nil && a.Year() >= afterYears) {
			break
		}
		id := csPick(s.Stage(), d)
		if _, err := s.Choose(id); err != nil {
			t.Fatalf("seed %d: Choose(%q) at stage %s: %v", seed, id, s.Stage(), err)
		}
		log = append(log, id)
	}
	return log, years, csSnap(s), lifeEnd
}

func csWantsFamily(l *engine.Life) bool {
	if main, _ := l.Pursuit(); main == "family" {
		return false
	}
	return slices.ContainsFunc(l.Pursuits(), func(p engine.PursuitInfo) bool { return p.ID == "family" && p.Available })
}

func csPick(stage engine.Stage, d *engine.Decision) string {
	has := func(id string) bool {
		return slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == id })
	}
	switch {
	case stage == engine.StageGate && has(engine.ChoiceStay):
		return engine.ChoiceStay
	case strings.HasPrefix(d.EventID, "offer:"): // stay in the Realm (ADR 0022)
		return engine.OfferDecline
	case strings.HasPrefix(d.EventID, "atheism_") && has("hold"):
		return "hold"
	case strings.HasPrefix(d.EventID, "atheism_") && has("retreat"):
		return "retreat"
	}
	return d.Choices[0].ID
}

func csChildren(figs []engine.Figure) (alive, all int) {
	for _, f := range figs {
		if f.Role == content.RoleChild {
			all++
			if f.Alive {
				alive++
			}
		}
	}
	return alive, all
}

// The Soul stays as long as the rebirth Offers allow: five are declined (years 5–45) before the Gate is forced at
// year 55 (ADR 0022).
const csReplayYears, csReplayActions = 50, 300

// csFindSeed finds a first Life with the requested roster and enough Afterlife
// years to exercise a long replay.
func csFindSeed(t *testing.T, c *content.Bundle, family bool, pass func([]engine.Figure) bool) uint64 {
	t.Helper()
	for seed := uint64(1); seed <= 300; seed++ {
		_, _, end, figs := csPlay(t, c, seed, family, csReplayYears, csReplayActions)
		if figs != nil && pass(figs) && end.After != nil && end.After.Year >= csReplayYears {
			return seed
		}
	}
	t.Fatal("no seed in 1..300 gives the wanted lineage and a long Afterlife")
	return 0
}

func csReplayExact(t *testing.T, c *content.Bundle, seed uint64, family bool) {
	t.Helper()
	log, _, played, _ := csPlay(t, c, seed, family, csReplayYears, csReplayActions)
	if played.After == nil || played.After.Year < csReplayYears {
		t.Fatalf("seed %d: the Soul stopped before %d Afterlife years (stage %s)", seed, csReplayYears, played.Stage)
	}
	// Pass the resolved Origin, as ReplaySoul asks.
	first, err := engine.StartSoul(c, seed, engine.Birth{})
	if err != nil {
		t.Fatal(err)
	}
	o := first.Life().Origin()
	b := engine.Birth{Year: o.Year, Territory: o.Territory}
	r, err := engine.ReplaySoul(c, seed, b, log)
	if err != nil {
		t.Fatalf("ReplaySoul(seed %d, %+v, %d actions): %v", seed, b, len(log), err)
	}
	r.AdvanceToDecision() // the play stopped at the next decision after its last answer
	if got, want := csJSON(t, csSnap(r)), csJSON(t, played); got != want {
		t.Fatalf("seed %d: ReplaySoul does not rebuild the Soul exactly\nplayed:   %s\nreplayed: %s", seed, want, got)
	}
}

func TestCycleSoulsProbe(t *testing.T) {
	t.Parallel()
	c := csLoad(t)

	t.Run("Life ending with living child Figures: replay through decades of Afterlife is exact", func(t *testing.T) {
		seed := csFindSeed(t, c, true, func(f []engine.Figure) bool { alive, _ := csChildren(f); return alive >= 1 })
		csReplayExact(t, c, seed, true)
	})

	t.Run("Life ending with no child at all (extinct lineage): replay is exact", func(t *testing.T) {
		seed := csFindSeed(t, c, false, func(f []engine.Figure) bool { _, all := csChildren(f); return all == 0 })
		csReplayExact(t, c, seed, false)
	})

	t.Run("several Souls of one player played one after another stay independent", func(t *testing.T) {
		kin := csFindSeed(t, c, true, func(f []engine.Figure) bool { alive, _ := csChildren(f); return alive >= 1 })
		other := csFindSeed(t, c, false, func(f []engine.Figure) bool { _, all := csChildren(f); return all == 0 })
		_, yearsAlone, aloneEnd, _ := csPlay(t, c, kin, true, csReplayYears, csReplayActions)
		csPlay(t, c, other, false, csReplayYears, csReplayActions) // another Soul of the same player, played in between
		csPlay(t, c, kin+1000, true, csReplayYears, csReplayActions)
		_, yearsAfter, afterEnd, _ := csPlay(t, c, kin, true, csReplayYears, csReplayActions)
		if a, b := csJSON(t, yearsAlone), csJSON(t, yearsAfter); a != b {
			t.Fatal("the same Soul shows different years once other Souls were played in the same process: cross-Soul data must enter only as recorded input")
		}
		if a, b := csJSON(t, aloneEnd), csJSON(t, afterEnd); a != b {
			t.Fatalf("the same Soul ends differently once other Souls were played\nalone: %s\nafter: %s", a, b)
		}
	})
}
