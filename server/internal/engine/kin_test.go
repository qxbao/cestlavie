package engine_test

import (
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// Friends and kin (ADR 0013, decision 7), tested through the public API with fixed seeds.

// No newborn sibling shares the given name of the Life or of another sibling, and twins come at the content's
// rate (life.yml figures.kin.twins.rate, about 1 in 70).
func TestSiblingsNeverShareANameAndTwinsAreRare(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	const lives = 1500
	twins := 0
	for seed := uint64(1); seed <= lives; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1960, Territory: "vietnam_north"})
		if err != nil {
			t.Fatal(err)
		}
		given := map[string]bool{strings.ToLower(l.Identity().BirthName.Given): true}
		hasTwin := false
		for _, f := range l.Figures() {
			if f.Role != content.RoleSibling {
				continue
			}
			g := strings.ToLower(f.BirthName.Given)
			if given[g] {
				t.Fatalf("seed %d: the sibling %q shares a given name", seed, f.Name)
			}
			given[g] = true
			if f.Twin {
				hasTwin = true
				if f.Age != 0 {
					t.Errorf("seed %d: the twin %q is %d years old, want 0", seed, f.Name, f.Age)
				}
			}
		}
		if hasTwin {
			twins++
		}
	}
	// 1.4% of 1500 is 21; a wide band keeps the check about the rate, not the seeds.
	if twins < 8 || twins > 45 {
		t.Errorf("%d of %d Lives were born with a twin, want about 1 in 70", twins, lives)
	}
}

// Choosing "giữ khoảng cách" with a parent turns the parent away: the parent's attachment does not rise and no
// closeness card or Moment for parents comes, until a reconciliation card succeeds.
func TestDistanceFromAParentSwitchesOffClosenessUntilReconciled(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	closeness := map[string]bool{"kin_parent_visit": true, "m_kin_parent_meal": true, "m_kin_parent_letter": true}
	plain := 0 // years the attachment to a parent rose while none was estranged: the check below is not vacuous
	for seed := uint64(1); seed <= 400; seed++ {
		s, err := engine.StartSoul(c, seed, engine.Birth{Year: 1985, Territory: "vietnam_south"})
		if err != nil {
			t.Fatal(err)
		}
		distanced := false
		for range 400 {
			estranged := estrangedParents(s.Life()) > 0
			attachment := parentAttachment(s.Life())
			years := advanceToDecision(s)
			for _, y := range years {
				for _, e := range y.Entries {
					if !estranged && closeness[e.EventID] {
						plain++
					}
					if estranged && closeness[e.EventID] {
						t.Fatalf("seed %d: %s drawn in %d while a parent is estranged", seed, e.EventID, y.Year)
					}
				}
			}
			if now := parentAttachment(s.Life()); estranged && now > attachment {
				t.Fatalf("seed %d: the attachment to an estranged parent rose from %d to %d", seed, attachment, now)
			} else if !estranged && now > attachment {
				plain++
			}
			p := s.Pending()
			if p == nil || s.Stage() != engine.StageLife {
				break
			}
			choice := p.Choices[0].ID
			if p.EventID == "kin_parent_quarrel" {
				choice, distanced = "distance", true
			}
			if p.EventID == "kin_reconcile_parent" && distanced {
				choice = "return_home" // a failed try plans another card; a success ends the estrangement
			}
			if _, err := s.Choose(choice); err != nil {
				t.Fatal(err)
			}
			if p.EventID == "kin_reconcile_parent" && distanced && estrangedParents(s.Life()) == 0 {
				if plain == 0 {
					t.Fatal("no rise of the attachment to a parent was ever seen, so the test proves nothing")
				}
				return // reconciled; the years in between held no closeness event
			}
		}
	}
	t.Skip("no sample seed reached the quarrel and its reconciliation")
}

// advanceToDecision runs the Soul to its next card and returns the years that passed.
func advanceToDecision(s *engine.Soul) []engine.Year {
	var out []engine.Year
	for range 200 {
		if s.Pending() != nil {
			break
		}
		years := s.Advance()
		out = append(out, years...)
		if len(years) == 0 {
			break
		}
	}
	return out
}

// parentAttachment is the summed attachment of the living parents.
func parentAttachment(l *engine.Life) int {
	n := 0
	for _, f := range l.Figures() {
		if f.Alive && (f.Role == content.RoleMother || f.Role == content.RoleFather) {
			n += f.Attachment
		}
	}
	return n
}

func estrangedParents(l *engine.Life) int {
	n := 0
	for _, f := range l.Figures() {
		if f.Alive && f.Estranged && (f.Role == content.RoleMother || f.Role == content.RoleFather) {
			n++
		}
	}
	return n
}
