//go:build slow

// Loại đầu vào: Kiếp lưu giữ nghề nông nghiệp, Kiếp lưu giữ nghề công nghiệp, Kiếp lưu giữ nghề dịch vụ, bản lưu mở lại, năm phát lại

package rpc_test

import (
	"os"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/store"
)

func TestWorkOutfitRPCProbe(t *testing.T) {
	const root = "../../../content"
	raw, err := os.ReadFile(root + "/occupations.yml")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue struct {
		Occupations []struct{ ID, Outfit string }
	}
	if err := yaml.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	outfits := make(map[string]string, len(catalogue.Occupations))
	for _, job := range catalogue.Occupations {
		outfits[job.ID] = job.Outfit
	}
	bundle, err := content.Load(os.DirFS(root))
	if err != nil {
		t.Fatal(err)
	}
	client, setToken, stop := startServerWithContent(t, bundle)
	t.Cleanup(stop)
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	q := store.New(pool)

	// Each fixed-seed choice log ends just after the first hire in shipped content.
	for _, tc := range []struct {
		name, occupation string
		seed             int64
		choices          []string
	}{
		{"Agriculture", "field_worker", 57, []string{"study", "help", "hero", "watch", "job:field_worker"}},
		{"Industry", "mechanic", 11, []string{"hero", "fight", "help", "stay", "job:mechanic"}},
		{"Services", "army_service", 50, []string{"hero", "help", "study", "confess", "confess", "job:army_service"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
			if err != nil {
				t.Fatal(err)
			}
			setToken(guest.Msg.GetToken())
			soul, err := uuid.Parse(guest.Msg.GetSoulId())
			if err != nil {
				t.Fatal(err)
			}
			life, err := q.CreateLife(ctx, store.CreateLifeParams{
				SoulID: soul, Seed: tc.seed, Territory: "uk", BirthYear: 1900,
				ContentVersion: bundle.Version, Choices: tc.choices,
			})
			if err != nil {
				t.Fatal(err)
			}
			id := life.ID.String()
			assertOutfit := func(t *testing.T, work *pb.WorkView) {
				t.Helper()
				if got := work.GetOccupation(); got != tc.occupation {
					t.Fatalf("WorkView.occupation = %q, want %q", got, tc.occupation)
				}
				message := work.ProtoReflect()
				field := message.Descriptor().Fields().ByName("outfit")
				if field == nil {
					t.Fatal("the RPC response WorkView lacks outfit")
				}
				if got, want := message.Get(field).String(), outfits[tc.occupation]; want == "" || got != want {
					t.Errorf("WorkView.outfit for %s = %q, want authored outfit %q", tc.occupation, got, want)
				}
			}
			t.Run("ReopenedLife", func(t *testing.T) {
				response, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: id}))
				if err != nil {
					t.Fatal(err)
				}
				assertOutfit(t, response.Msg.GetLife().GetWork())
			})
			t.Run("PlaybackYear", func(t *testing.T) {
				response, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: id}))
				if err != nil {
					t.Fatal(err)
				}
				years := response.Msg.GetYears()
				if len(years) == 0 {
					t.Fatal("the employed Life produced no playback Year")
				}
				assertOutfit(t, years[0].GetWork())
			})
		})
	}
}
