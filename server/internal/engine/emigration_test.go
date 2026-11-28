package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// A Life born in India in 1935 takes the free row "Tìm hiểu cơ hội ra nước ngoài" at 22 (1957). Its card the next year
// offers the Commonwealth route to Britain and none of the routes that were closed to it (the Soviet labour
// agreement is Vietnamese; the American quota law is from 1968). Following the route through the gates ends, on
// some seeds, with the Life living in the UK with the fact `migrated`, and a replay from the log gives the same state.
func TestEmigrationRouteFollowsEraAndReplays(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	birth := engine.Birth{Year: 1935, Territory: "india"}
	for seed := uint64(1); seed <= 120; seed++ {
		soul, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		var log []string
		started, offered := false, false
		answer := func(choice string) {
			log = append(log, choice)
			if _, err := soul.Choose(choice); err != nil {
				t.Fatalf("seed %d: %q: %v", seed, choice, err)
			}
		}
		for soul.Stage() == engine.StageLife && soul.Life().Age() < 45 {
			years := soul.AdvanceWithSpending()
			if !started && soul.Life().Age() >= 22 && len(years) > 0 && years[len(years)-1].Investments != nil {
				options := years[len(years)-1].Investments.Options
				if i := slices.IndexFunc(options, func(o engine.SpendOption) bool { return o.ID == "explore_abroad" }); i >= 0 {
					answer(options[i].ChoiceID)
					started = true
				}
			}
			for p := soul.Pending(); p != nil && soul.Stage() == engine.StageLife; p = soul.Pending() {
				pick := p.Choices[0].ID
				if p.EventID == "abroad_scout" {
					ids := make([]string, 0, len(p.Choices))
					for _, ch := range p.Choices {
						ids = append(ids, ch.ID)
					}
					if !slices.Contains(ids, "uk_work") || slices.Contains(ids, "ussr_labour") || slices.Contains(ids, "usa_work") {
						t.Fatalf("seed %d: routes offered to India in 1958: %v", seed, ids)
					}
					offered, pick = true, "uk_work"
				}
				answer(pick)
			}
		}
		if !offered || soul.Stage() != engine.StageLife || soul.Life().Residence().Territory != "uk" {
			continue
		}
		replayed, err := engine.ReplaySoul(c, seed, birth, log)
		if err != nil {
			t.Fatal(err)
		}
		got, want := replayed.Life(), soul.Life()
		if got.Residence() != want.Residence() || !reflect.DeepEqual(got.Facts(), want.Facts()) {
			t.Fatalf("seed %d: replay differs: %v %v", seed, got.Facts(), want.Facts())
		}
		if !slices.ContainsFunc(want.Facts(), func(f engine.FactView) bool { return f.ID == "migrated" && f.Value == "uk" }) {
			t.Fatalf("seed %d: a Life in the UK should carry migrated=uk: %v", seed, want.Facts())
		}
		return
	}
	t.Fatal("no seed emigrated to the UK")
}
