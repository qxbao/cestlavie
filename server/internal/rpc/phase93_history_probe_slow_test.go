//go:build slow

// Loại đầu vào: sinh giữa giai đoạn, hai giai đoạn giao nhau ở mốc năm, ghi chú qua nhiều lượt Advance

package rpc_test

import (
	"os"
	"testing"

	"connectrpc.com/connect"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

func TestPhase93HistoryAdvance(t *testing.T) {
	bundle, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	const territory = "usa"
	place := bundle.World.Territory(territory)
	for year := 1960; year <= 1983; year++ {
		place.At(year).Mortality = content.NewMortality(0, 0, 0)
	}
	for _, year := range []int{1963, 1977, 1983} {
		place.At(year).Mortality = content.NewMortality(1, 1, 1)
	}
	bundle.Occupations = nil
	bundle.Life.EventChance = 1
	bundle.Events = []*content.Event{{
		ID: "school_visit", Title: "Một buổi đến trường", Weight: 1, Once: true,
		Choices: []content.Choice{{ID: "visit", Label: "Ghé qua", Outcomes: []content.Outcome{{Weight: 1}}}},
	}}

	client, setToken, stop := startServerWithContent(t, bundle)
	defer stop()
	ctx := t.Context()
	account, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(account.Msg.Token)

	for _, tc := range []struct {
		name       string
		born, died int
		briefs     map[string]int
	}{
		{"BirthMidPeriod", 1960, 1963, map[string]int{"usa/1945-1975": 1960}},
		{"InclusivePeriodBoundary", 1974, 1977, map[string]int{"usa/1945-1975": 1974, "usa/1975-2000": 1975}},
		{"AdvanceAcrossDecisionPages", 1980, 1983, map[string]int{"usa/1975-2000": 1980}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type expectedNote struct {
				text, source string
				firstYear    int
			}
			want := map[string]expectedNote{}
			for id, firstYear := range tc.briefs {
				for _, fact := range bundle.Brief(id).Facts {
					if note := fact.Note; note != nil {
						want[note.ID] = expectedNote{note.Text, fact.Source, firstYear}
					}
				}
			}
			if len(want) == 0 {
				t.Fatal("the selected briefs need notes to exercise the Advance payload")
			}

			start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{Territory: territory, BirthYear: int32(tc.born)}))
			if err != nil {
				t.Fatal(err)
			}
			view := start.Msg.GetLife()
			seen := map[string]int{}
			shown := map[int]bool{}
			decisions := 0
			for pages := 0; pages < 8 && view.GetStage() == "life"; pages++ {
				cursor := view.GetDecisionNo()
				result, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: view.GetLifeId(), DecisionNo: &cursor}))
				if err != nil {
					t.Fatal(err)
				}
				view = result.Msg.GetLife()
				for _, year := range result.Msg.GetYears() {
					shown[int(year.GetYear())] = true
					for _, note := range year.GetResidence().GetHistoryNotes() {
						expect, eligible := want[note.GetId()]
						if !eligible || int(year.GetYear()) < expect.firstYear ||
							note.GetText() != expect.text || note.GetSource() != expect.source {
							t.Errorf("unexpected note in %d: %v", year.GetYear(), note)
						}
						seen[note.GetId()]++
					}
				}
				if card := lastDecision(result.Msg); card != nil && view.GetStage() == "life" {
					chosen, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
						LifeId: view.GetLifeId(), DecisionNo: view.GetDecisionNo(), ChoiceId: card.Choices[0].GetId(),
					}))
					if err != nil {
						t.Fatal(err)
					}
					view = chosen.Msg.GetLife()
					decisions++
				}
			}
			if !shown[tc.born] || !shown[tc.died] || decisions == 0 {
				t.Fatalf("expected consecutive Advance pages with a decision from %d to %d, got %v and %d decisions",
					tc.born, tc.died, shown, decisions)
			}
			for id := range want {
				if got := seen[id]; got != 1 {
					t.Errorf("%s appeared %d times across the Life's Advance responses, want 1", id, got)
				}
			}
		})
	}
}
