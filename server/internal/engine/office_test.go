package engine_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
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
		// Before its minimum years the next Office is not on offer, and a note says how long is left.
		for _, o := range s.Life().Investments().Options {
			if o.ID == bid {
				t.Fatal("the next Office was offered before its minimum years")
			}
		}
		if !slices.ContainsFunc(s.Life().Investments().Options, func(o engine.SpendOption) bool {
			return o.ID == "require.politics" && !o.Affordable && strings.Contains(o.Hint, "thêm")
		}) {
			t.Fatal("no note says how long the Office must be held before the next bid")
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
				power := s.Life().Stats().Power
				if _, err := s.Choose(o.ChoiceID); err != nil {
					t.Fatal(err)
				}
				log = append(log, o.ChoiceID)
				if _, err := s.Choose(o.ChoiceID); err == nil {
					t.Fatal("a second bid in the same year was accepted")
				}
				won := s.Life().Work().Office.ID == "department_director"
				// Taking the second Office grants offices.yml rules.enter at once, times its rung (2).
				if want := min(100, power+2*c.Offices.Rules.Enter.Stats["power"]); won && s.Life().Stats().Power < want {
					t.Fatalf("Power %d after taking the second Office, want at least %d", s.Life().Stats().Power, want)
				}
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

// A Coup (ADR 0017, fixture testdata/fixture-office/events/fx_coup.yml plus the shipped chain in
// content/events/office_coup.yml): only a general of a Polity whose row allows coups draws the plot card; a strike
// that works puts the Life in the top politics Office by way "coup", and one that fails, followed by surrender,
// ends in prison or execution and without the Office.
func TestCoupSeizesTheTopOfficeOrEndsTheOffice(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-office"))
	birth := engine.Birth{Year: 1920, Territory: "vietnam_south"}
	// strike drives a seed to the strike card and answers it; ok reports whether the plot got that far.
	strike := func(seed uint64) (*engine.Soul, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := driveTo(t, s, nil, "coup_strike"); !ok {
			return nil, false
		}
		if _, err := s.Choose("strike"); err != nil {
			t.Fatal(err)
		}
		return s, true
	}
	seized := func(s *engine.Soul) bool {
		o := s.Life().Work().Office
		return o != nil && o.Top && o.Track == "politics"
	}
	won, ok := seedsearch.First(1, 300, func(seed uint64) bool { s, ok := strike(seed); return ok && seized(s) })
	if !ok {
		t.Fatal("no seed's coup seizes the top Office")
	}
	if s, _ := strike(won); s.Life().Work().Office.Title != "Tổng thống" {
		t.Errorf("the coup seized %q, want the top of the rvn politics track", s.Life().Work().Office.Title)
	}
	lost, ok := seedsearch.First(1, 300, func(seed uint64) bool { s, ok := strike(seed); return ok && !seized(s) })
	if !ok {
		t.Fatal("no seed's coup fails")
	}
	s, _ := strike(lost)
	if _, ok := driveTo(t, s, nil, "coup_exposed"); !ok {
		t.Fatal("a failed strike is not followed by the exposure card")
	}
	if _, err := s.Choose("surrender"); err != nil {
		t.Fatal(err)
	}
	if s.Life().Work().Office != nil {
		t.Error("the Office survived a failed coup")
	}
	if s.Stage() == engine.StageLife && !hasFact(s.Life(), "in_prison") {
		t.Error("a surrendered plotter is neither in prison nor executed")
	}
}

func hasFact(l *engine.Life, id string) bool {
	for _, f := range l.Facts() {
		if f.ID == id {
			return true
		}
	}
	return false
}

// An Office survives a change of Polity only into one that follows it (ADR 0017, `follows`): a state minister of the
// Dominion of India is still one in the Republic of India.
func TestOfficeCarriesIntoAFollowingPolity(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-office"))
	birth := engine.Birth{Year: 1908, Territory: "india"}
	reaches := func(seed uint64) (*engine.Soul, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := driveTo(t, s, nil, "fx_office_india"); !ok {
			return nil, false
		}
		if _, err := s.Choose("accept"); err != nil {
			t.Fatal(err)
		}
		for s.Life().Year() < 1952 && s.Stage() == engine.StageLife {
			s.AdvanceToDecision()
			if p := s.Pending(); p != nil && s.Stage() == engine.StageLife {
				if _, err := s.Choose(p.Choices[0].ID); err != nil {
					t.Fatal(err)
				}
			}
		}
		return s, s.Stage() == engine.StageLife
	}
	seed, ok := seedsearch.First(1, 300, func(seed uint64) bool { _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no seed lives from the appointment of 1948 to 1952")
	}
	s, _ := reaches(seed)
	if o := s.Life().Work().Office; o == nil || o.ID != "state_minister" {
		t.Errorf("in %d the Life holds %+v, want the state minister's Office carried into the Republic", s.Life().Year(), o)
	}
}
