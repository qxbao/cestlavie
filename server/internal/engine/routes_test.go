package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// The route board (ADR 0016): a Life in India around 2000, when nine table routes are open to it, is offered at most
// `offers` of them, and a route that is open but not on this year's board cannot be taken.
func TestRouteBoardOffersADrawOfTheOpenRoutes(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	open := []string{"uk_work", "usa_work", "china_work", "study_usa", "study_uk", "study_russia", "study_china", "marriage_usa", "marriage_uk"}
	birth := engine.Birth{Year: 1976, Territory: "india"}
	for seed := uint64(1); seed <= 60; seed++ {
		soul, err := engine.StartSoul(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		started := false
		for soul.Stage() == engine.StageLife && soul.Life().Age() < 34 {
			years := soul.AdvanceWithSpending()
			if !started && soul.Life().Age() >= 22 && len(years) > 0 && years[len(years)-1].Investments != nil {
				options := years[len(years)-1].Investments.Options
				if i := slices.IndexFunc(options, func(o engine.SpendOption) bool { return o.ID == "explore_abroad" }); i >= 0 {
					if _, err := soul.Choose(options[i].ChoiceID); err != nil {
						t.Fatal(err)
					}
					started = true
				}
			}
			for p := soul.Pending(); p != nil && soul.Stage() == engine.StageLife; p = soul.Pending() {
				if p.EventID != "abroad_scout" {
					if _, err := soul.Choose(p.Choices[0].ID); err != nil {
						t.Fatal(err)
					}
					continue
				}
				var routes []string
				for _, ch := range p.Choices {
					if slices.Contains(open, ch.ID) {
						routes = append(routes, ch.ID)
					}
				}
				if age := soul.Life().Age(); age > 35 || len(routes) == 0 || len(routes) > c.Routes.Offers {
					t.Fatalf("seed %d at %d: the board offers %d routes %v, want 1..%d", seed, age, len(routes), routes, c.Routes.Offers)
				}
				missing := slices.IndexFunc(open, func(id string) bool { return !slices.Contains(routes, id) })
				if _, err := soul.Choose(open[missing]); err == nil {
					t.Fatalf("seed %d: route %q was taken although the board did not offer it (%v)", seed, open[missing], routes)
				}
				return
			}
		}
	}
	t.Fatal("no seed reached the route board")
}
