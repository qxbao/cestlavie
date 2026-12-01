package engine_test

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// Homesickness (ADR 0032, fixture testdata/fixture-homesick: ten points a year away, a band from 30, the way home
// shut from 2010): a Life born in Britain that moves to America at 20 reaches the band after three years, with its
// line and its label among the facts; a trip home (the shipped "Về thăm quê" row) takes the band away the next year;
// once the way home is shut the row is locked with the closure's reason; a replay of the log ends the same.
func TestHomesicknessVisitAndClosure(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	delete(files, "homesick.yml")
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-homesick"))
	c.Investment.Spends = append(c.Investment.Spends, content.Spend{ID: "test_move_usa", Title: "Sang Mỹ", MoveTo: "usa", MaxPerYear: 1})
	birth := engine.Birth{Year: 1975, Territory: "uk"}
	const visit = "visit_home_flight_cheap"

	run := func(seed uint64) (*engine.Life, []string, string) {
		life, err := engine.Start(c, seed, birth)
		if err != nil {
			return nil, nil, err.Error()
		}
		var p played
		p.live(t, life, 20)
		log := p.log
		act := func(spend string) error {
			a := fmt.Sprintf("invest:%d:spend:%s", life.Year()-1, spend)
			if _, err := life.Choose(a); err != nil {
				return err
			}
			log = append(log, a)
			return nil
		}
		if life.Status() == engine.Dead || act("test_move_usa") != nil {
			return nil, nil, "no move at 20"
		}
		arrived := life.Year() - 1
		var years []engine.Year
		step := func() bool {
			years = append(years, life.Advance()...)
			if life.Status() == engine.Dead {
				return false
			}
			d := life.Pending()
			log = append(log, d.Choices[0].ID)
			_, err := life.Choose(d.Choices[0].ID)
			return err == nil
		}
		for life.Year()-1 < 2001 || life.Year()-1 >= 2007 {
			if life.Year()-1 >= 2007 || !step() {
				return nil, nil, "no year in 2001–2006 to visit from"
			}
		}
		for _, y := range years {
			if y.Year < arrived+3 && slices.ContainsFunc(y.Entries, func(e engine.Entry) bool { return e.EventID == "homesick_fx" }) {
				return nil, nil, fmt.Sprintf("the band's line came in %d, before three years away", y.Year)
			}
		}
		lined := slices.ContainsFunc(years, func(y engine.Year) bool {
			return slices.ContainsFunc(y.Entries, func(e engine.Entry) bool { return e.EventID == "homesick_fx" })
		})
		if !lined || !slices.ContainsFunc(life.Facts(), func(f engine.FactView) bool { return f.ID == content.HomesickFact }) {
			return nil, nil, "after years away the Life shows no homesickness band"
		}
		visited := life.Year() - 1
		if err := act(visit); err != nil {
			return nil, nil, "the trip home was refused: " + err.Error()
		}
		years = nil
		for life.Year()-1 < 2010 {
			if !step() {
				return nil, nil, "died before 2010"
			}
		}
		eased := false
		for _, y := range years {
			if y.Year == visited+1 && y.FactsChanged && !slices.ContainsFunc(y.Facts, func(f engine.FactView) bool { return f.ID == content.HomesickFact }) {
				eased = true
			}
		}
		if !eased {
			return nil, nil, "the band did not lift the year after the trip home"
		}
		locked := ""
		for _, o := range life.Investments().Options {
			if o.ID == visit {
				locked = o.Locked
			}
		}
		if locked != "fx đóng" {
			return nil, nil, fmt.Sprintf("with the way home shut the trip home is locked with %q", locked)
		}
		if act(visit) == nil {
			return nil, nil, "a locked trip home was taken"
		}
		return life, log, ""
	}
	seed, ok := seedsearch.First(1, 300, func(seed uint64) bool { _, _, why := run(seed); return why == "" })
	if !ok {
		_, _, why := run(1)
		t.Fatalf("no Life showed homesickness, a trip home and a closure (seed 1: %s)", why)
	}
	life, log, _ := run(seed)
	replay, err := engine.Replay(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replay.Facts(), life.Facts()) || replay.Stats() != life.Stats() {
		t.Fatal("the replay does not end with the same homesickness and stats")
	}
}
