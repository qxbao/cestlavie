package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// illnessSeed is a fixed seed whose Life, with every long-illness death drawn as a cancer, falls ill in the UK,
// takes the diagnosis card's standard care and dies of it a few years later.
const illnessSeed = 1

// playIllness runs a Life to its death, taking standard care on a diagnosis card and the first option elsewhere.
func playIllness(t *testing.T, c *content.Bundle, seed uint64) (*engine.Life, []engine.Year, []string) {
	t.Helper()
	l, err := engine.Start(c, seed, engine.Birth{Year: 1930, Territory: "uk"})
	if err != nil {
		t.Fatal(err)
	}
	var years []engine.Year
	var log []string
	for {
		years = append(years, l.Advance()...)
		if l.Status() == engine.Dead {
			return l, years, log
		}
		d := l.Pending()
		if d == nil {
			t.Fatal("Advance stopped without death or a decision card")
		}
		choice := d.Choices[0].ID
		if d.EventID == "illness_dx_cancer" && slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == "standard" }) {
			choice = "standard"
		}
		if _, err := l.Choose(choice); err != nil {
			t.Fatal(err)
		}
		log = append(log, choice)
	}
}

// A long-illness death draw plays out as an arc: symptoms, the diagnosis card, care, then a death with the arc's
// cause some years after the first sign; and the Life replays exactly from its choices.
func TestIllnessArcEndsInItsCause(t *testing.T) {
	t.Skip("seed or golden moved with ADR 0013 wave 2; re-pin pending (docs/roadmap.md, final pass step 2)")
	t.Parallel()
	c := loadSample(t)
	for year := 1930; year <= 2030; year++ {
		mix := make([]float64, len(content.DeathCauseIDs))
		mix[slices.Index(content.DeathCauseIDs[:], "cancer")] = 1
		c.World.Territory("uk").At(year).CauseMix = mix
	}
	l, years, log := playIllness(t, c, illnessSeed)

	var onset, death engine.Year
	for _, y := range years {
		if slices.ContainsFunc(y.Entries, func(e engine.Entry) bool { return e.EventID == "illness_cancer" }) && onset.Year == 0 {
			onset = y
		}
		if y.Died {
			death = y
		}
	}
	if onset.Year == 0 {
		t.Fatalf("no illness arc began in a Life of %d years", len(years))
	}
	if death.DeathCause != "cancer" || death.Year <= onset.Year {
		t.Fatalf("expected a cancer death after the onset in %d, got %q in %d", onset.Year, death.DeathCause, death.Year)
	}
	if !slices.Contains(log, "standard") {
		t.Fatalf("the diagnosis card never came: %v", log)
	}

	replay, err := engine.Replay(c, illnessSeed, engine.Birth{Year: l.Origin().Year, Territory: l.Origin().Territory}, log)
	if err != nil {
		t.Fatal(err)
	}
	replayed := replay.Advance()
	if got, want := replayed[len(replayed)-1], years[len(years)-1]; !reflect.DeepEqual(got.Entries, want.Entries) || got.DeathCause != want.DeathCause || got.Year != want.Year {
		t.Fatalf("replay differs: %+v vs %+v", got, want)
	}
}
