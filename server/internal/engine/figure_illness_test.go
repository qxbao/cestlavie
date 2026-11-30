package engine_test

import (
	"os"
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A Figure's death can come after a last illness (life.yml figures.kin.illness; fixture testdata/fixture-context):
// the Life is told when the illness begins, a card gated on kin.ill comes while it lasts (also after a replay from the
// choice log), and the Figure lives until the year the illness set and is dead after it. Figures once died without
// warning, so no card could see a death coming.
func TestFigureLastIllness(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))
	birth := engine.Birth{Year: 1930, Territory: "uk"}
	reaches := func(seed uint64) ([]string, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, false
		}
		return driveTo(t, s, nil, "fx_ctx_kin_ill")
	}
	seed, ok := seedsearch.First(1, 400, func(seed uint64) bool { _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no Life met the card gated on a parent's last illness")
	}
	log, _ := reaches(seed)
	s, err := engine.ReplaySoul(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := driveTo(t, s, log, "fx_ctx_kin_ill"); !ok {
		t.Fatal("the replay from the choice log did not stop at the kin.ill card")
	}
	i := slices.IndexFunc(s.Life().Figures(), func(f engine.Figure) bool {
		return f.Alive && f.IllUntil > 0 && (f.Role == "mother" || f.Role == "father")
	})
	if i < 0 {
		t.Fatal("the kin.ill card came with no living parent in a last illness")
	}
	ill := s.Life().Figures()[i]
	if _, err := s.Choose("go"); err != nil {
		t.Fatal(err)
	}
	told := slices.ContainsFunc(s.PlayedYears(), func(y engine.Year) bool { // the card's year counts once answered
		return slices.ContainsFunc(y.Entries, func(e engine.Entry) bool { return e.EventID == "figure_ill" })
	})
	if !told {
		t.Error("the Life was not told that the parent fell ill")
	}
	for s.Stage() == engine.StageLife {
		year, alive := s.Life().Year(), s.Life().Figures()[i].Alive
		if year < ill.IllUntil && !alive {
			t.Fatalf("the parent died by %d, before the end of the illness in %d", year, ill.IllUntil)
		}
		if year > ill.IllUntil {
			if alive {
				t.Fatalf("the parent is alive in %d, past the end of the illness in %d", year, ill.IllUntil)
			}
			return
		}
		s.AdvanceToDecision()
		if p := s.Pending(); p != nil && s.Stage() == engine.StageLife {
			if _, err := s.Choose(p.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
}
