//go:build slow

// Loại đầu vào: Kiếp lưu giữ nghề nông nghiệp, Kiếp lưu giữ nghề công nghiệp, Kiếp lưu giữ nghề dịch vụ, bản lưu mở lại, năm phát lại

package rpc_test

import (
	"os"
	"slices"
	"testing"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/rpc"
	"cestlavie/server/internal/seedsearch"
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

	// Each choice log ends just after the first hire in shipped content: the lowest seed whose first job board offers
	// the Occupation (ADR 0014: searched, never pinned).
	for _, tc := range []struct{ name, occupation string }{
		{"Agriculture", "field_worker"},
		{"Industry", "mechanic"},
		{"Services", "army_service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			birth := engine.Birth{Year: 1900, Territory: "uk"}
			seed, ok := seedsearch.First(1, 2000, func(seed uint64) bool { _, ok := hiredLog(bundle, seed, birth, tc.occupation); return ok })
			if !ok {
				t.Fatalf("no Life's first job board offered %s", tc.occupation)
			}
			choices, _ := hiredLog(bundle, seed, birth, tc.occupation)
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
				SoulID: soul, Seed: int64(seed), Territory: birth.Territory, BirthYear: int32(birth.Year),
				ContentVersion: rpc.SoulVersion(bundle), Choices: choices,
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

// hiredLog plays the Life of seed with its first options up to its first job board and takes the Occupation there;
// it returns the choice log, or false when the board does not offer it.
func hiredLog(c *content.Bundle, seed uint64, birth engine.Birth, occupation string) ([]string, bool) {
	s, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		return nil, false
	}
	var log []string
	for range 200 {
		s.AdvanceToDecision()
		d := s.Pending()
		if d == nil || s.Stage() != engine.StageLife {
			return nil, false
		}
		choice := d.Choices[0].ID
		if d.EventID == content.JobOfferID {
			if !slices.ContainsFunc(d.Choices, func(o engine.ChoiceOption) bool { return o.ID == "job:"+occupation }) {
				return nil, false
			}
			choice = "job:" + occupation
		}
		if _, err := s.Choose(choice); err != nil {
			return nil, false
		}
		log = append(log, choice)
		if d.EventID == content.JobOfferID {
			return log, true
		}
	}
	return nil, false
}
