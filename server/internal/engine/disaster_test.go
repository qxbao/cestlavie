package engine_test

import (
	"os"
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// A hard year (ADR 0027, content/disasters.yml; fixture testdata/fixture-context): a farming Life of northern Vietnam
// living through the famine of 1944–1945 gets the famine's line under its sourced name, a card gated on
// `disaster_event`, `disaster` and `disaster_hit` comes only in those years, and leaving for town on it moves the
// Life to the city (the `residence` hook), also after a replay from the choice log.
func TestHardYearReachesLedgerCardsAndResidence(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-context"))
	birth := engine.Birth{Year: 1925, Territory: "vietnam_north"}
	reaches := func(seed uint64) ([]string, bool) {
		s, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Error(err)
			return nil, false
		}
		return driveTo(t, s, nil, "fx_ctx_hard_year")
	}
	seed, ok := seedsearch.First(1, 400, func(seed uint64) bool { _, ok := reaches(seed); return ok })
	if !ok {
		t.Fatal("no farming Life met the card gated on the 1945 famine")
	}
	log, _ := reaches(seed)
	s, err := engine.ReplaySoul(c, seed, birth, log)
	if err != nil {
		t.Fatal(err)
	}
	if s.AdvanceToDecision(); s.Pending() == nil || s.Pending().EventID != "fx_ctx_hard_year" {
		t.Fatal("the replayed Life does not stand on the famine card again")
	}
	if y := s.Life().Year(); y < 1944 || y > 1945 {
		t.Fatalf("the card gated on the famine came in %d, outside 1944–1945", y)
	}
	told := slices.ContainsFunc(s.PlayedYears(), func(y engine.Year) bool {
		return y.Year == 1944 && slices.ContainsFunc(y.Entries, func(e engine.Entry) bool {
			return e.EventID == "disaster_famine" && e.Title == "Nạn đói năm Giáp Thân – Ất Dậu"
		})
	})
	if !told {
		t.Error("the 1944 ledger has no line of the famine under its name")
	}
	if _, err := s.Choose("fx_hard_leave"); err != nil {
		t.Fatal(err)
	}
	if kind := s.Life().Residence().Kind; kind != "urban" {
		t.Errorf("leaving for town left the Life in %q", kind)
	}
	again, err := engine.ReplaySoul(c, seed, birth, append(log, "fx_hard_leave"))
	if err != nil || again.Life().Residence().Kind != "urban" {
		t.Errorf("the move to town did not survive a replay: %v", err)
	}
}
