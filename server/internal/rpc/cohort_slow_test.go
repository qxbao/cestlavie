//go:build slow

package rpc_test

import (
	"context"
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"

	pb "cestlavie/server/gen/cestlavie/v1"
)

// The Cohort Chronicle: other players' finished Lives of the same Territory and decade are counted with their median
// age and their most frequent Realms; an account that opts out stops counting, and a cohort under five Lives shows
// nothing (no small group can be told apart).
func TestCohortCountsOthersAndRespectsPrivacy(t *testing.T) {
	ctx := context.Background()
	client, setToken, stop := startServer(t)
	defer stop()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var tokens []string
	for i, age := range []int{40, 50, 60, 70, 80, 90} {
		soul, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
		if err != nil {
			t.Fatal(err)
		}
		setToken(soul.Msg.Token)
		tokens = append(tokens, soul.Msg.Token)
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1953, Territory: "france"}))
		if err != nil {
			t.Fatal(err)
		}
		realm := "paradise"
		if i%3 == 0 {
			realm = "purgatory"
		}
		chronicle := fmt.Sprintf(`[{"no":1,"birth_year":1953,"territory":"france","faith":"christian","age":%d,"realm":%q,"realms":[%q],"ending":"dissolved","kalpa":1}]`, age, realm, realm)
		if _, err := pool.Exec(ctx, `UPDATE lives SET status = 'dissolved', chronicle = $2, closed_at = now() WHERE id = $1`,
			start.Msg.Life.LifeId, chronicle); err != nil {
			t.Fatal(err)
		}
	}
	viewer, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	cohort := func() *pb.GetCohortResponse {
		setToken(viewer.Msg.Token)
		res, err := client.GetCohort(ctx, connect.NewRequest(&pb.GetCohortRequest{Territory: "france", BirthYear: 1957}))
		if err != nil {
			t.Fatal(err)
		}
		return res.Msg
	}
	c := cohort()
	if c.Lives != 6 || c.MedianAge != 70 || c.Decade != 1950 || len(c.Realms) != 2 || c.Realms[0].Id != "paradise" || c.Realms[0].Count != 4 {
		t.Fatalf("want 6 Lives, median 70, paradise 4 first: %v", c)
	}
	setToken(tokens[0])
	if res, err := client.SetCohortPrivacy(ctx, connect.NewRequest(&pb.CohortPrivacy{Private: true})); err != nil || !res.Msg.Private {
		t.Fatalf("opting out failed: %v", err)
	}
	if c := cohort(); c.Lives != 5 {
		t.Fatalf("an account that opted out still counts: %v", c)
	}
	setToken(tokens[1])
	if _, err := client.SetCohortPrivacy(ctx, connect.NewRequest(&pb.CohortPrivacy{Private: true})); err != nil {
		t.Fatal(err)
	}
	if c := cohort(); c.Lives != 0 || c.MedianAge != 0 || len(c.Realms) != 0 {
		t.Fatalf("a cohort of four must show nothing: %v", c)
	}
}
