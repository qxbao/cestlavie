package engine_test

import (
	"os"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A Life in prison (ADR 0015, fixture testdata/fixture-confinement/events/fx_prison.yml) lives apart from its household, meets
// no job board and draws only the card written for the prison, until the planned release six years on; after it
// the ordinary card comes back.
func TestPrisonConfinesTheDrawUntilRelease(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-confinement")) // its own tree: the cards would crowd out the shared fixture
	birth := engine.Birth{Year: 1975, Territory: "uk"}
	reaches := func(seed uint64) (*engine.Soul, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, false
		}
		_, ok := driveTo(t, s, nil, "fx_prison_trial")
		return s, ok
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no seed reaches the trial card")
	}
	s, _ := reaches(seed)
	jailed := s.Life().Year()
	if _, err := s.Choose("plead"); err != nil {
		t.Fatal(err)
	}
	if mother, ok := figureOf(s.Life(), content.RoleMother); ok && !mother.Apart {
		t.Error("the mother still lives with a Life in prison")
	}

	inside := 0
	for range 50 {
		s.AdvanceToDecision()
		p := s.Pending()
		if p == nil || s.Stage() != engine.StageLife {
			t.Fatalf("the Life ended before its release (year %d)", s.Life().Year())
		}
		if p.EventID == "fx_prison_release" {
			if got := s.Life().Year(); got != jailed+6 {
				t.Errorf("released in %d, want %d (six years after the trial)", got, jailed+6)
			}
			break
		}
		switch p.EventID {
		case "fx_prison_inside":
			inside++
		default:
			t.Fatalf("a Life in prison drew %q in %d", p.EventID, s.Life().Year())
		}
		if _, err := s.Choose(p.Choices[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	if inside == 0 {
		t.Error("the prison card was never drawn during the sentence")
	}
	if _, err := s.Choose("leave"); err != nil {
		t.Fatal(err)
	}
	if _, ok := driveTo(t, s, nil, "fx_prison_outside"); !ok {
		t.Error("the ordinary card does not come back after the release")
	}
}
