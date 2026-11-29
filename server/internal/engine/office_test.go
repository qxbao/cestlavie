package engine_test

import (
	"fmt"
	"os"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// An Office (ADR 0017, fixture testdata/fixture-office/events/fx_office.yml): a card puts the Life in the first
// politics Office of its Polity; after its minimum years the Spend & invest panel offers a bid for the next one, taken
// at most once a year; a won bid moves the Life up, a card's hook demotes it, and the choice log replays it all.
func TestOfficeBidsClimbAndAHookDemotes(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-office"))
	birth := engine.Birth{Year: 1970, Territory: "vietnam_north"}
	const bid = "politics.department_director"
	type run struct {
		s   *engine.Soul
		log []string
	}
	// play drives to the appointment, takes it, then keeps choosing until the bid row appears and takes it once.
	play := func(seed uint64) (run, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		log, ok := driveTo(t, s, nil, "fx_office_appoint")
		if !ok {
			return run{}, false
		}
		if _, err := s.Choose("accept"); err != nil {
			t.Fatal(err)
		}
		log = append(log, "accept")
		if o := s.Life().Work().Office; o == nil || o.ID != "district_chair" || o.Rank != 1 {
			t.Fatalf("the hook put the Life in %+v, want the first politics Office", o)
		}
		for range 20 {
			s.AdvanceToDecision()
			p := s.Pending()
			if p == nil || s.Stage() != engine.StageLife {
				return run{}, false
			}
			for _, o := range s.Life().Investments().Options {
				if o.ID != bid || !o.Affordable {
					continue
				}
				if _, err := s.Choose(o.ChoiceID); err != nil {
					t.Fatal(err)
				}
				log = append(log, o.ChoiceID)
				if _, err := s.Choose(o.ChoiceID); err == nil {
					t.Fatal("a second bid in the same year was accepted")
				}
				won := s.Life().Work().Office.ID == "department_director"
				return run{s, log}, won
			}
			log = append(log, p.Choices[0].ID)
			if _, err := s.Choose(p.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
		return run{}, false
	}
	seed, ok := seedsearch.First(1, 300, func(seed uint64) bool { _, ok := play(seed); return ok })
	if !ok {
		t.Fatal("no seed wins the bid for the second Office")
	}
	r, _ := play(seed)
	won := r.s.Life().Year()
	log, ok := driveTo(t, r.s, r.log, "fx_office_review")
	if !ok {
		t.Fatal("the review card on office.id and office.years never came")
	}
	if got := r.s.Life().Year(); got < won+2 {
		t.Errorf("the review came in %d, before two years in the Office won in %d", got, won)
	}
	if _, err := r.s.Choose("accept"); err != nil {
		t.Fatal(err)
	}
	log = append(log, "accept")
	if o := r.s.Life().Work().Office; o == nil || o.ID != "district_chair" {
		t.Fatalf("the demote hook left %+v, want the first Office", o)
	}
	replayed, err := engine.ReplaySoul(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(replayed.Life().Work().Office), fmt.Sprint(r.s.Life().Work().Office); got != want {
		t.Errorf("replayed Office %s, want %s", got, want)
	}
}
