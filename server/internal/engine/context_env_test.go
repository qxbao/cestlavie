package engine_test

import (
	"os"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// Card conditions read the context values (fixture testdata/fixture-context): a card gated on the Temperament is
// drawn, and a card gated on `fact_age` comes, and not before two years after the fact was set. These values were once
// filled only for the stat adaptation and the job search, so card odds on them never fired.
func TestCardConditionsReadTemperamentAndFactAge(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))
	birth := engine.Birth{Year: 1975, Territory: "uk"}
	reaches := func(seed uint64) (*engine.Soul, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, false
		}
		_, ok := driveTo(t, s, nil, "fx_ctx_temperament")
		return s, ok
	}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool { _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no Life met the card gated on its Temperament")
	}
	s, _ := reaches(seed)
	set := s.Life().Year()
	if _, err := s.Choose("go"); err != nil {
		t.Fatal(err)
	}
	if _, ok := driveTo(t, s, nil, "fx_ctx_fact_age"); !ok {
		t.Fatal("the card gated on fact_age never came")
	}
	// The random draw also rolls the event chance, so the card comes in the first drawn year from set+2 on.
	if got := s.Life().Year(); got < set+2 {
		t.Errorf("the fact_age card came in %d, before %d (two years after the fact was set)", got, set+2)
	}
}
