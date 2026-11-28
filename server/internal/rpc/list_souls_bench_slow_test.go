//go:build slow

package rpc_test

import (
	"testing"

	"connectrpc.com/connect"

	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/rpc"
)

func BenchmarkListSoulsLargeAccount(b *testing.B) {
	client, setToken, stop := startServer(b)
	defer stop()
	ctx := b.Context()
	guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		b.Fatal(err)
	}
	setToken(guest.Msg.Token)
	const souls = rpc.MaxRunningSouls // an account holds at most this many running Souls
	for range souls {
		if _, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1900, Territory: "uk"})); err != nil {
			b.Fatal(err)
		}
	}
	for b.Loop() {
		list, err := client.ListSouls(ctx, connect.NewRequest(&pb.ListSoulsRequest{}))
		if err != nil {
			b.Fatal(err)
		}
		if len(list.Msg.Souls) != souls {
			b.Fatalf("listed %d Souls, want %d", len(list.Msg.Souls), souls)
		}
	}
}
