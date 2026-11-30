package engine_test

import (
	"fmt"
	"strings"
	"testing"

	"cestlavie/server/internal/engine"
)

// A log saved before ADR 0024 gains the card of every answer; the annotated log replays to the same Soul, and an
// answer whose card is no longer the one drawn stops the replay at that action, which is where a Soul moved to new
// content is cut.
func TestAnsweredCardsInTheLog(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	first := func(d *engine.Decision) string { return d.Choices[0].ID }
	_, log, _ := playSoul(t, c, 11, cycleBirth, false, first)
	if len(log) < 3 {
		t.Fatalf("the Life answered %d cards; the test needs at least 3", len(log))
	}
	if !engine.LogNeedsCards(log) {
		t.Fatal("a log of bare answers does not ask for its cards")
	}
	annotated, err := engine.AnnotateLog(c, 11, cycleBirth, log)
	if err != nil {
		t.Fatal(err)
	}
	if engine.LogNeedsCards(annotated) {
		t.Fatalf("the annotated log still has bare answers: %q", annotated)
	}
	for i, e := range annotated {
		if !strings.HasPrefix(e, log[i]+"@") || len(e) == len(log[i])+1 {
			t.Fatalf("entry %d %q does not carry the card of %q", i, e, log[i])
		}
	}
	bare, err := engine.ReplaySoul(c, 11, cycleBirth, log)
	if err != nil {
		t.Fatal(err)
	}
	again, err := engine.ReplaySoul(c, 11, cycleBirth, annotated)
	if err != nil {
		t.Fatal(err)
	}
	if bare.Life().Year() != again.Life().Year() || bare.Life().Stats() != again.Life().Stats() {
		t.Fatal("the annotated log replays to another Soul")
	}

	k := len(annotated) / 2
	changed := append([]string(nil), annotated...)
	choice, _, _ := strings.Cut(changed[k], "@")
	changed[k] = choice + "@a_card_no_longer_drawn"
	_, err = engine.ReplaySoul(c, 11, cycleBirth, changed)
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("replay action #%d:", k)) {
		t.Fatalf("a changed card at action %d gave %v", k, err)
	}
}
