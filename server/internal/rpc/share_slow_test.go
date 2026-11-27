//go:build slow

package rpc_test

import (
	"os"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/proto"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

func TestSharedLife(t *testing.T) {
	ctx := t.Context()
	bundle, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for year := bundle.World.From; year <= bundle.World.To; year++ {
		bundle.World.Territory("uk").At(year).Mortality = content.NewMortality(0, 0, 0)
	}
	owner, token, stop := startServerWithContent(t, bundle)
	defer stop()
	guest, err := owner.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	token(guest.Msg.Token)
	start, err := owner.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1937, Territory: "uk"}))
	if err != nil {
		t.Fatal(err)
	}
	source := start.Msg.Life
	advance, err := owner.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: source.LifeId}))
	if err != nil {
		t.Fatal(err)
	}
	played, decision := advance.Msg.Life, lastDecision(advance.Msg)
	if played.DecisionNo != 0 || played.Year <= source.Year || len(decision.GetChoices()) == 0 {
		t.Fatalf("expected years of play and an unanswered card before the first logged choice: year=%d actions=%d", played.Year, played.DecisionNo)
	}
	share, err := owner.CreateLifeShare(ctx, connect.NewRequest(&pb.CreateLifeShareRequest{LifeId: source.LifeId, LifeNo: 1}))
	if err != nil || len(share.Msg.ShareId) < 22 {
		t.Fatalf("no opaque share was created: %v, %v", share, err)
	}
	id := share.Msg.ShareId
	chosen, err := owner.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
		LifeId: source.LifeId, DecisionNo: played.DecisionNo, ChoiceId: decision.GetChoices()[0].GetId(),
	}))
	if err != nil {
		t.Fatal(err)
	}
	token("")
	if _, err := owner.GetSharedLife(ctx, connect.NewRequest(&pb.GetSharedLifeRequest{ShareId: source.LifeId})); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("the Soul row ID is not a share link: %v", err)
	}
	get := func(id string) *connect.Request[pb.GetSharedLifeRequest] {
		return connect.NewRequest(&pb.GetSharedLifeRequest{ShareId: id})
	}
	view, err := owner.GetSharedLife(ctx, get(id))
	if err != nil {
		t.Fatal(err)
	}
	if view.Msg.Replay.GetYear() != played.Year || !proto.Equal(view.Msg.Replay.GetStats(), played.Stats) ||
		view.Msg.Chronicle.GetBirthYear() != 1937 || view.Msg.Chronicle.GetAge() != played.Age {
		t.Fatalf("shared Life is at year %d and Chronicle age %d, want year %d and age %d",
			view.Msg.Replay.GetYear(), view.Msg.Chronicle.GetAge(), played.Year, played.Age)
	}
	if _, err := owner.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: source.LifeId})); connect.CodeOf(err) != connect.CodeUnauthenticated {
		t.Fatalf("signed-out viewer could advance the source: %v", err)
	}

	next := *bundle
	next.Version += "-next"
	visitor, visitorToken, closeVisitor := startServerWithContent(t, &next)
	defer closeVisitor()
	fallback, err := visitor.GetSharedLife(ctx, get(id))
	if err != nil || fallback.Msg.Replay != nil || !proto.Equal(fallback.Msg.Chronicle, view.Msg.Chronicle) {
		t.Fatalf("version mismatch did not use the stored Chronicle: %v, %v", fallback, err)
	}
	account, err := visitor.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	visitorToken(account.Msg.Token)
	fresh, err := visitor.ReplaySharedLife(ctx, connect.NewRequest(&pb.ReplaySharedLifeRequest{ShareId: id}))
	if err != nil || fresh.Msg.Life.BirthYear != 1937 || fresh.Msg.Life.LifeId == source.LifeId || fresh.Msg.Life.DecisionNo != 0 {
		t.Fatalf("replay did not start a fresh Life: %v, %v", fresh, err)
	}
	freshLink, err := visitor.CreateLifeShare(ctx, connect.NewRequest(&pb.CreateLifeShareRequest{LifeId: fresh.Msg.Life.LifeId, LifeNo: 1}))
	if err != nil {
		t.Fatal(err)
	}
	freshShared, err := visitor.GetSharedLife(ctx, get(freshLink.Msg.ShareId))
	if err != nil || freshShared.Msg.Seed != view.Msg.Seed || freshShared.Msg.Replay.GetYear() != 1937 || freshShared.Msg.Chronicle.GetAge() != 0 {
		t.Fatalf("replay share should still be at birth with the original seed: %v, %v", freshShared, err)
	}
	token(guest.Msg.Token)
	unchanged, err := owner.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: source.LifeId}))
	if err != nil || !proto.Equal(unchanged.Msg.Life, chosen.Msg.Life) {
		t.Fatalf("the signed-out visit and seeded play changed the source Life: %v, %v", unchanged, err)
	}
}
