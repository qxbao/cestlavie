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
	// Focus sets are age-banded and a newborn has none, so the Focus is taken at school age (the client clock may
	// run ahead of the server). Random seed: a card before then refuses the action; retry with a new Soul if so.
	var guest *connect.Response[pb.CreateGuestSoulResponse]
	var source *pb.LifeView
	var advance *connect.Response[pb.ActOnWorkResponse]
	for tries := 0; advance == nil; tries++ {
		guest, err = owner.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		token(guest.Msg.Token)
		start, err := owner.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1937, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		source = start.Msg.Life
		advance, err = owner.ActOnWork(ctx, connect.NewRequest(&pb.ActOnWorkRequest{
			LifeId: source.LifeId, AtYear: 1943, Action: "focus", Target: "sports",
		}))
		if err != nil && tries >= 50 {
			t.Fatal(err)
		}
	}
	played := advance.Msg.Life
	if played.GetDecisionNo() != 1 || played.GetYear() <= source.Year || len(advance.Msg.Years) == 0 {
		t.Fatalf("Focus did not return a later stretch: %v", played)
	}
	decision := advance.Msg.Years[len(advance.Msg.Years)-1].Decision
	if len(decision.GetChoices()) == 0 {
		t.Fatal("expected the Focus stretch to end at a card")
	}
	share, err := owner.CreateLifeShare(ctx, connect.NewRequest(&pb.CreateLifeShareRequest{
		LifeId: source.LifeId, LifeNo: 1, DisplayedYear: &played.Year,
	}))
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
	birth := int32(1937)
	early, err := owner.CreateLifeShare(ctx, connect.NewRequest(&pb.CreateLifeShareRequest{
		LifeId: source.LifeId, LifeNo: 1, DisplayedYear: &birth,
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
	if view.Msg.ProtoReflect().Descriptor().Fields().ByNumber(3) != nil {
		t.Fatal("public share still exposes a seed")
	}
	earlyView, err := owner.GetSharedLife(ctx, get(early.Msg.ShareId))
	if err != nil || earlyView.Msg.Replay.GetYear() != birth || earlyView.Msg.Chronicle.GetAge() != 0 ||
		len(earlyView.Msg.Replay.GetDeeds()) != 0 || !proto.Equal(earlyView.Msg.Replay.GetStats(), source.Stats) {
		t.Fatalf("birth-year share included later progress: %v, %v", earlyView, err)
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
	earlyFallback, err := visitor.GetSharedLife(ctx, get(early.Msg.ShareId))
	if err != nil || earlyFallback.Msg.Replay != nil || !proto.Equal(earlyFallback.Msg.Chronicle, earlyView.Msg.Chronicle) {
		t.Fatalf("version mismatch did not preserve the birth-year cutoff: %v, %v", earlyFallback, err)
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
	if err != nil || freshShared.Msg.Replay.GetYear() != 1937 || freshShared.Msg.Chronicle.GetAge() != 0 ||
		!proto.Equal(fresh.Msg.Life.Identity, source.Identity) {
		t.Fatalf("replay share should start at birth with the original identity: %v, %v", freshShared, err)
	}
	token(guest.Msg.Token)
	unchanged, err := owner.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: source.LifeId}))
	if err != nil {
		t.Fatal(err)
	}
	// A reopened Life also carries its current year's history notes, which Choose does not resend.
	reopened := proto.Clone(unchanged.Msg.Life).(*pb.LifeView)
	reopened.Residence.HistoryNotes = nil
	if !proto.Equal(reopened, chosen.Msg.Life) {
		t.Fatalf("the signed-out visit and seeded play changed the source Life: %v", unchanged)
	}
}
