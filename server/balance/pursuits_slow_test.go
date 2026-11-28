//go:build slow

package balance_test

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

func TestPhase6fPursuitProgression(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []struct {
		id    string
		birth engine.Birth
	}{
		{"monk", engine.Birth{Year: 1900, Territory: "vietnam_north"}},
		{"spy", engine.Birth{Year: 1930, Territory: "uk"}},
		{"trafficker", engine.Birth{Year: 1950, Territory: "uk"}},
		{"artist", engine.Birth{Year: 1920, Territory: "vietnam_north"}},
		{"revolutionary", engine.Birth{Year: 1905, Territory: "vietnam_north"}},
		{"healer", engine.Birth{Year: 1920, Territory: "uk"}},
	} {
		t.Run(path.id, func(t *testing.T) {
			if c.Pursuit(path.id) == nil {
				t.Fatalf("Pursuit %s is missing", path.id)
			}
			// The ladder cards are draws among the whole shipped catalogue: search the seeds in parallel for the
			// first Life that climbs it (ADR 0014). Every seed below that one is played, so its errors are reported.
			var mu sync.Mutex
			errs := map[uint64]error{}
			seed, ok := seedsearch.First(1, 2048, func(seed uint64) bool {
				_, reached, err := playLadder(c, path.id, path.birth, seed)
				if err != nil {
					mu.Lock()
					errs[seed] = err
					mu.Unlock()
				}
				return err == nil && reached
			})
			for s, err := range errs {
				if !ok || s < seed {
					t.Errorf("seed %d: %v", s, err)
				}
			}
			if !ok {
				t.Fatal("no seeded Life entered the Pursuit and played from its first tier to a successful peak")
			}
			entered, _, _ := playLadder(c, path.id, path.birth, seed)
			t.Logf("seed %d entered at age %d and completed the ladder", seed, entered)
		})
	}
}

func playLadder(c *content.Bundle, id string, birth engine.Birth, seed uint64) (age int, reached bool, err error) {
	life, err := engine.Start(c, seed, birth)
	if err != nil {
		return 0, false, err
	}
	prefix := "path_" + id + "_"
	dark := id == "spy" || id == "trafficker"
	sawEntry, sawMiddle := false, false
	for life.Status() != engine.Dead {
		if life.Status() == engine.Deciding {
			card := life.Pending()
			if id == "monk" {
				switch {
				case strings.HasPrefix(card.EventID, prefix+"5_") && !sawMiddle:
					return age, false, fmt.Errorf("peak %s appeared before monastic responsibilities", card.EventID)
				case strings.HasPrefix(card.EventID, prefix+"3_") && !sawEntry:
					return age, false, fmt.Errorf("monastic responsibilities %s appeared before entry", card.EventID)
				}
			}
			choice := card.Choices[0].ID
			entries, err := life.Choose(choice)
			if err != nil {
				return age, false, err
			}
			sawEntry = sawEntry || strings.HasPrefix(card.EventID, prefix+"1_")
			sawMiddle = sawMiddle || sawEntry && strings.HasPrefix(card.EventID, prefix+"3_")
			if sawMiddle && strings.HasPrefix(card.EventID, prefix+"5_") {
				if dark && !slices.ContainsFunc(life.Deeds(), func(d engine.Deed) bool {
					return strings.HasPrefix(d.EventID, prefix) && (d.Kind == "fraud" || d.Kind == "violence")
				}) {
					continue
				}
				for _, entry := range entries {
					if slices.ContainsFunc(entry.Effects, func(e engine.Effect) bool {
						return e.Stat == "power" && e.Delta > 0
					}) {
						return age, true, nil
					}
				}
			}
			continue
		}
		main, _ := life.Pursuit()
		target := id
		// Switch after enough time in Faith to bring Spirituality above the old entry and middle bands.
		if id == "monk" && life.Age() < 40 {
			target = "faith"
		}
		if main != target && slices.ContainsFunc(life.Pursuits(), func(p engine.PursuitInfo) bool {
			return p.ID == target && p.Available
		}) {
			if err := life.SetPursuit(life.Year()-1, target, ""); err != nil {
				return age, false, err
			}
			if target == id {
				age = life.Age()
			}
			main = target
		}
		year := life.Year()
		if err := life.SetPursuit(year, main, ""); err != nil && life.Year() == year && life.Status() == engine.Running {
			return age, false, err
		}
	}
	return age, false, nil
}
