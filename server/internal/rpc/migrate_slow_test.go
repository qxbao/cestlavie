//go:build slow

package rpc_test

import (
	"bytes"
	"slices"
	"testing"
	"testing/fstest"

	"connectrpc.com/connect"

	"cestlavie/server/content"
	pb "cestlavie/server/gen/cestlavie/v1"
)

// A Soul saved on older content moves to the current content (ADR 0018): after a wording change it goes on with
// nothing lost and no notice; after a change that its log no longer fits, it keeps the start of its log that still
// plays and reports the year its world changed. Before, both left the Soul outdated, to be restarted from birth.
func TestSoulsMoveToNewContent(t *testing.T) {
	ctx := t.Context()
	base := contentWithout(t).(fstest.MapFS)
	load := func(files fstest.MapFS) *content.Bundle {
		t.Helper()
		b, err := content.Load(files)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// retitled copies the content with one card title reworded: wording only, a new content version.
	retitled := func(from, to string) fstest.MapFS {
		t.Helper()
		files := fstest.MapFS{}
		for name, f := range base {
			files[name] = f
		}
		const name = "events/milestones.yml"
		raw := base[name].Data
		if !bytes.Contains(raw, []byte(from)) {
			t.Fatalf("%s has no %q", name, from)
		}
		files[name] = &fstest.MapFile{Data: bytes.Replace(raw, []byte(from), []byte(to), 1)}
		return files
	}

	// Play a Life on the original content until it has answered three cards.
	original := load(base)
	client, setToken, stop := startServerWithContent(t, original)
	guest, err := client.CreateGuestSoul(ctx, connect.NewRequest(&pb.CreateGuestSoulRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	setToken(guest.Msg.Token)
	// The server draws a random seed: a Life that dies too soon is dropped and another one started. Play on until a
	// card after the first was answered with one of its own authored options (a job board's options are made by the
	// engine), so the content change below can take that option away.
	var lifeID string
	var cards []string // the event of each answered card, in order
	broken := -1       // the answered card the changed content breaks
	breakable := func(event, choice string) bool {
		e := original.Event(event)
		return e != nil && slices.ContainsFunc(e.Choices, func(c content.Choice) bool { return c.ID == choice })
	}
	for attempt := 0; broken < 0 && attempt < 20; attempt++ {
		if lifeID != "" {
			if _, err := client.DeleteSoul(ctx, connect.NewRequest(&pb.DeleteSoulRequest{LifeId: lifeID})); err != nil {
				t.Fatal(err)
			}
		}
		start, err := client.StartLife(ctx, connect.NewRequest(&pb.StartLifeRequest{BirthYear: 1950, Territory: "uk"}))
		if err != nil {
			t.Fatal(err)
		}
		lifeID, cards = start.Msg.Life.LifeId, nil
		for guard := 0; broken < 0 && guard < 80; guard++ {
			a, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: lifeID}))
			if err != nil {
				t.Fatal(err)
			}
			d := lastDecision(a.Msg)
			if d == nil {
				if a.Msg.Life.Status != pb.LifeStatus_LIFE_STATUS_RUNNING {
					break
				}
				continue
			}
			if _, err := client.Choose(ctx, connect.NewRequest(&pb.ChooseRequest{
				LifeId: lifeID, DecisionNo: a.Msg.Life.DecisionNo, ChoiceId: d.Choices[0].Id,
			})); err != nil {
				t.Fatal(err)
			}
			cards = append(cards, d.EventId)
			if len(cards) > 1 && breakable(d.EventId, d.Choices[0].Id) {
				broken = len(cards) - 1
			}
		}
	}
	if broken < 0 {
		t.Fatalf("no Life answered an authored card after its first in 20 tries")
	}
	saved, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatal(err)
	}
	stop()

	// Wording only: the Soul is listed as playable and opens where it was, with no notice.
	reworded := load(retitled(`title: "Ngưỡng cửa trưởng thành"`, `title: "Bước vào đời"`))
	if reworded.Version == original.Version {
		t.Fatal("the reworded content must have a new version")
	}
	client, setToken, stop = startServerWithContent(t, reworded)
	setToken(guest.Msg.Token)
	souls, err := client.ListSouls(ctx, connect.NewRequest(&pb.ListSoulsRequest{}))
	if err != nil {
		t.Fatal(err)
	}
	if len(souls.Msg.Souls) != 1 || souls.Msg.Souls[0].Outdated {
		t.Fatalf("a reworded Soul must stay playable: %+v", souls.Msg.Souls)
	}
	moved, err := client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatal(err)
	}
	if v := moved.Msg.Life; v.DecisionNo != saved.Msg.Life.DecisionNo || v.Year != saved.Msg.Life.Year || v.WorldChangedYear != 0 {
		t.Fatalf("after a wording change the Soul goes on as it was: decision %d year %d changed %d, want %d %d 0",
			v.DecisionNo, v.Year, v.WorldChangedYear, saved.Msg.Life.DecisionNo, saved.Msg.Life.Year)
	}
	stop()

	// A later answered card loses the option the log took: the Soul keeps the answers before it and says when its
	// world changed.
	changed := load(retitled(`title: "Ngưỡng cửa trưởng thành"`, `title: "Ngưỡng cửa"`))
	card := changed.Event(cards[broken])
	for i := range card.Choices {
		card.Choices[i].ID += "_reworked"
	}
	client, setToken, stop = startServerWithContent(t, changed)
	defer stop()
	setToken(guest.Msg.Token)
	moved, err = client.GetLife(ctx, connect.NewRequest(&pb.GetLifeRequest{LifeId: lifeID}))
	if err != nil {
		t.Fatalf("a Soul whose log no longer fits must still open: %v", err)
	}
	v := moved.Msg.Life
	if v.DecisionNo >= saved.Msg.Life.DecisionNo || v.DecisionNo < 1 || v.WorldChangedYear == 0 {
		t.Fatalf("the Soul keeps the start of its log that still plays and reports the change: decision %d (was %d), changed %d",
			v.DecisionNo, saved.Msg.Life.DecisionNo, v.WorldChangedYear)
	}
	if _, err := client.Advance(ctx, connect.NewRequest(&pb.AdvanceRequest{LifeId: lifeID})); err != nil {
		t.Fatalf("the moved Soul plays on: %v", err)
	}
}
