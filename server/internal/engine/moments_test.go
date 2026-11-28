package engine_test

import (
	"os"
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
