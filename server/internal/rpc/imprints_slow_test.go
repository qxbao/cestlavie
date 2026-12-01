//go:build slow

package rpc_test

import (
	"context"
	"os"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/protobuf/proto"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

// The Imprint Book (ADR 0022) lists every Imprint by its hint until the account has met it; a new Soul may start
// only with a pickable Imprint the account has met, and then holds it from birth. A play action that records an
// Imprint the book did not hold yet carries its notice once (ADR 0030).
func TestImprintBookAndStartingImprint(t *testing.T) {
	ctx := context.Background()
	bundle, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	const territory, born = "uk", 2000
	// Keep the first Advance in the Life so the only notice is for the starting Imprint.
	for year := born; year <= bundle.World.To; year++ {
		bundle.World.Territory(territory).At(year).Mortality = content.NewMortality(0, 0, 0)
	}
	client, setToken, stop := startServerWithContent(t, bundle)
	defer stop()
	guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(guest.Msg.Token)
	entry := func(id string) *pb.ImprintBookEntry {
		t.Helper()
		book, err := client.GetImprintBook(ctx, connect.NewRequest(&pb.GetImprintBookRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(book.Msg.Imprints, func(e *pb.ImprintBookEntry) bool { return e.Id == id })
		if i < 0 {
			t.Fatalf("the book lists every Imprint, %q is missing", id)
		}
		return book.Msg.Imprints[i]
	}
	if e := entry("oath"); e.Met || e.Text != "" || e.Hint == "" || !e.Pickable {
		t.Fatalf("an unmet Imprint shows only its hint: %+v", e)
	}
	if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{Imprint: "oath"})); connect.CodeOf(err) != connect.CodeInvalidArgument {
		t.Fatalf("a new Soul cannot start with an Imprint the account has not met, got %v", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "INSERT INTO account_imprints (account_id, imprint_id) VALUES ($1::uuid, 'oath')", guest.Msg.SoulId); err != nil {
		t.Fatal(err)
	}
	if e := entry("oath"); !e.Met || e.Text == "" || len(e.Effects) == 0 {
		t.Fatalf("a met Imprint shows its text and effects: %+v", e)
	}
	started, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{
		Imprint: "oath", BirthYear: born, Territory: territory,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if im := started.Msg.Life.Imprints; len(im) != 1 || im[0].Id != "oath" || im[0].LifeNo != 0 {
		t.Fatalf("the new Soul holds the starting Imprint from birth: %v", im)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM account_imprints WHERE account_id = $1::uuid", guest.Msg.SoulId); err != nil {
		t.Fatal(err)
	}
	notices := func() []*pb.ImprintNotice {
		t.Helper()
		adv, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: started.Msg.Life.LifeId}))
		if err != nil {
			t.Fatal(err)
		}
		return adv.Msg.Life.Notices
	}
	if n := notices(); len(n) != 1 || n[0].Kind != "imprint" || n[0].Id != "oath" || n[0].Name == "" {
		t.Fatalf("the first action that records the Imprint brings its notice: %v", n)
	}
	if n := notices(); len(n) != 0 {
		t.Fatalf("a notice comes once: %v", n)
	}
}

// withoutNotices is the batch with its Imprint notices cleared: notices come once, with the action that recorded them
// (ADR 0030), so a retried batch reproduces everything but them.
func withoutNotices(m *pb.AdvanceResponse) *pb.AdvanceResponse {
	c := proto.Clone(m).(*pb.AdvanceResponse)
	if c.Life != nil {
		c.Life.Notices = nil
	}
	return c
}
