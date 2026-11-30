package engine_test

import (
	"os"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// Judgment reads the ended Life's facts (fixture testdata/fixture-context): a Life wrongly convicted as an adult is
// sent by the Underworld's Judgment to the City of the Wrongly Dead (content/afterlife/judgment.yml), whatever age it
// dies at. Judgment conditions once saw only the Faith, Deeds, age and cause of death.
func TestJudgmentReadsTheWrongConviction(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))
	birth := engine.Birth{Year: 1920, Territory: "vietnam_north_central"}
	judged := func(seed uint64) (*engine.Soul, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, false
		}
		if _, ok := driveTo(t, s, nil, "fx_ctx_wrongly"); !ok {
			return nil, false
		}
		if _, err := s.Choose("fx_wrongly_bear"); err != nil {
			t.Fatal(err)
		}
		for range 300 {
			s.AdvanceToDecision()
			if s.Stage() != engine.StageLife {
				break
			}
			if p := s.Pending(); p != nil {
				if _, err := s.Choose(p.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
			}
		}
		v := s.Verdict()
		return s, v != nil && v.Cosmology == "underworld" && !v.Dissolution
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { _, ok := judged(seed); return ok })
	if !ok {
		t.Fatal("no wrongly convicted Life reached the Underworld's Judgment")
	}
	s, _ := judged(seed)
	if v := s.Verdict(); v.Realm != "wrongly_dead" {
		t.Errorf("a wrongly convicted Life was judged into %q, want wrongly_dead", v.Realm)
	}
}
