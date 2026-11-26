// Loại đầu vào: con có người chơi là cha, con có Figure là cha, hậu duệ nhiều thế hệ trong Afterlife

package identityprobe_test

import (
	"slices"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

func westernSurname(name string) string {
	parts := strings.Fields(name)
	if len(parts) < 2 {
		return ""
	}
	return parts[len(parts)-1]
}

func TestPaternalSurnameAtBirth(t *testing.T) {
	c := identityContent(t)
	for _, tc := range []struct{ kind, sex string }{
		{"child of a player who is the father", "male"},
		{"child of a Figure who is the father", "female"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			b := engine.Birth{Territory: "usa", Year: 1960}
			if birthSex(startBirth(t, c, 1, b)) == "" {
				t.Fatal("a Life must record sex before a parent can be identified")
			}
			seen := 0
			for seed := uint64(1); seed <= 96 && seen < 4; seed++ {
				s := familySoul(t, c, b, seed)
				if birthSex(s.Life()) != tc.sex {
					continue
				}
				playFamilyLife(t, s)
				l := s.Life()
				surname := westernSurname(birthName(l))
				if tc.sex == "female" {
					// A single spouse makes the father unambiguous in the public roster.
					var spouses []engine.Figure
					for _, f := range l.Figures() {
						if f.Role == content.RoleSpouse {
							spouses = append(spouses, f)
						}
					}
					if len(spouses) != 1 {
						continue
					}
					surname = westernSurname(spouses[0].Name)
				}
				if surname == "" {
					t.Fatalf("seed %d: the father has no family name", seed)
				}
				for _, f := range l.Figures() {
					if f.Role != content.RoleChild {
						continue
					}
					seen++
					if got := westernSurname(f.Name); got != surname {
						t.Errorf("seed %d: child %q has surname %q, father has %q", seed, f.Name, got, surname)
					}
				}
			}
			if seen < 4 {
				t.Errorf("played family Lives but observed only %d children with an identifiable father", seen)
			}
		})
	}
}

func TestSimulatedDescendantNames(t *testing.T) {
	c := identityContent(t)
	t.Run("descendants born after the ancestor's death", func(t *testing.T) {
		for seed := uint64(1); seed <= 96; seed++ {
			s := familySoul(t, c, engine.Birth{Territory: "uk", Year: 1890}, seed)
			playFamilyLife(t, s)
			firstGeneration := map[string]bool{}
			for _, f := range s.Life().Figures() {
				if f.Role == content.RoleChild && f.Alive {
					firstGeneration[f.BirthName.Display] = true
				}
			}
			if len(firstGeneration) == 0 {
				continue
			}
			for range 256 {
				a := s.Afterlife()
				if a != nil {
					for _, f := range a.Living() {
						if f.Generation == 1 && !firstGeneration[f.BirthName.Display] {
							t.Errorf("surviving child was given a new birth name in the Afterlife view: %q", f.BirthName.Display)
						}
						if f.Generation == 1 && f.MarriedSurname != "" && westernSurname(f.Name) != f.MarriedSurname {
							t.Errorf("married descendant %q does not show her married surname %q", f.Name, f.MarriedSurname)
						}
						if f.Generation >= 2 {
							if westernSurname(f.Name) == "" {
								t.Errorf("simulated descendant in generation %d has no given and family name: %q", f.Generation, f.Name)
							}
							return
						}
					}
				}
				if s.Closed() || s.Lives() > 1 || !familyStep(t, s) {
					break
				}
			}
		}
		t.Fatal("no family Life produced a simulated descendant born after its death")
	})
}

func familySoul(t *testing.T, c *content.Bundle, b engine.Birth, seed uint64) *engine.Soul {
	t.Helper()
	s, err := engine.StartSoul(c, seed, b)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func playFamilyLife(t *testing.T, s *engine.Soul) {
	t.Helper()
	for range 256 {
		if s.Stage() != engine.StageLife {
			return
		}
		l := s.Life()
		if main, _ := l.Pursuit(); main != "family" && s.Pending() == nil && slices.ContainsFunc(l.Pursuits(), func(p engine.PursuitInfo) bool {
			return p.ID == "family" && p.Available
		}) {
			if err := s.SetPursuit(l.Year(), "family", ""); err != nil {
				t.Fatal(err)
			}
		}
		if !familyStep(t, s) {
			t.Fatal("a Life in progress did not advance")
		}
	}
	t.Fatal("the family Life did not reach Judgment")
}

func familyStep(t *testing.T, s *engine.Soul) bool {
	t.Helper()
	d := s.Pending()
	if d == nil {
		return len(s.Advance()) > 0 || s.Pending() != nil
	}
	if len(d.Choices) == 0 {
		return false
	}
	choice := d.Choices[0].ID
	for _, o := range d.Choices {
		if (s.Stage() == engine.StageGate && o.ID == engine.ChoiceStay) ||
			(strings.HasPrefix(d.EventID, "atheism_") && (o.ID == "hold" || o.ID == "retreat")) {
			choice = o.ID
			break
		}
	}
	if _, err := s.Choose(choice); err != nil {
		t.Fatalf("Choose(%q) at %q: %v", choice, d.EventID, err)
	}
	return true
}
