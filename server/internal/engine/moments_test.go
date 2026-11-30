package engine_test

import (
	"os"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// A fixed-seed Life gets the second stream: one cohort-survival line for every milestone age it survives
// (the expected ages are the ledger's design: 1, 5, 10, then every ten years), and Moments once any exist.
func TestLedgerSecondStream(t *testing.T) {
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := engine.Start(c, 7, engine.Birth{Year: 1960, Territory: "uk"})
	if err != nil {
		t.Fatal(err)
	}
	var cohort, moments, deathAge int
	for l.Status() != engine.Dead {
		for _, y := range l.Advance() {
			for _, e := range y.Entries {
				switch {
				case e.EventID == "cohort_survival" && e.Kind == "system":
					cohort++
				case e.Kind == "moment":
					moments++
				}
			}
			if y.Died {
				deathAge = y.Age
			}
		}
		if d := l.Pending(); d != nil {
			if _, err := l.Choose(d.Choices[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	want := 0
	for _, a := range []int{1, 5, 10, 20, 30, 40, 50, 60, 70, 80, 90} {
		if a < deathAge {
			want++
		}
	}
	if cohort != want {
		t.Fatalf("cohort survival lines = %d, want %d for a death at age %d", cohort, want, deathAge)
	}
	if len(c.Moments) > 0 && deathAge > 10 && moments == 0 {
		t.Fatalf("a Life of %d years drew no Moment from %d cards", deathAge, len(c.Moments))
	}
}

// A Soul's Afterlife gets its own passive lines every year: Afterlife Moments and system lines (the
// design asks for 2-4 lines a year; the floor here is deliberately low, the measure is tools/balancesim -ledger).
func TestAfterlifeLedgerLines(t *testing.T) {
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for seed := uint64(1); seed <= 30; seed++ {
		s, err := engine.StartSoul(c, seed, engine.Birth{Year: 1960, Territory: "uk"})
		if err != nil {
			t.Fatal(err)
		}
		years, lines := 0, 0
		for guard := 0; guard < 2000 && years < 30; guard++ {
			if st := s.Stage(); st != engine.StageLife && st != engine.StageJudgment && st != engine.StageAfterlife {
				break
			}
			if d := s.Pending(); d != nil {
				id := d.Choices[0].ID
				if strings.HasPrefix(d.EventID, "offer:") {
					id = engine.OfferDecline // stay: the ledger is what is measured
				}
				if _, err := s.Choose(id); err != nil {
					t.Fatal(err)
				}
				continue
			}
			inAfterlife := s.Stage() == engine.StageAfterlife
			ys := s.Advance()
			for _, y := range ys {
				if !inAfterlife {
					continue
				}
				years++
				for _, e := range y.Entries {
					if e.Kind == engine.KindMoment || e.Kind == engine.KindSystem {
						lines++
					}
				}
			}
			if len(ys) == 0 {
				break
			}
		}
		if years >= 20 {
			if lines*2 < years {
				t.Fatalf("seed %d: %d Afterlife years gave %d moment and system lines, want at least one every two years", seed, years, lines)
			}
			return
		}
	}
	t.Fatal("no sample Soul lived an Afterlife of 20 years")
}
