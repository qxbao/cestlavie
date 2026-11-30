package engine_test

import (
	"math"
	"os"
	"strings"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// kinRun is what one fixture-kin Life showed: the wedding prospect against the spouse it brought, the shared pay,
// the divorce against the net worth it split, the friends kept and the siblings' birth order (ADR 0023).
type kinRun struct {
	prospect, spouse          engine.Figure
	partnerPay                bool
	wedWorth, before, divorce float64
	divorced                  bool
	maxFriends, oldFriends    int
	siblingsLabelled          bool
	log                       []string
}

func playKin(t *testing.T, c *content.Bundle, seed uint64, birth engine.Birth) kinRun {
	t.Helper()
	s, err := engine.StartSoul(c, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	var r kinRun
	r.siblingsLabelled = true
	for range 300 {
		s.AdvanceToDecision()
		l := s.Life()
		friends := 0
		for _, f := range l.Figures() {
			switch {
			case f.Alive && f.Role == content.RoleFriend:
				friends++
			case f.Role == content.RoleOldFriend:
				r.oldFriends++
			case f.Role == content.RoleSibling:
				older := f.Age > l.Age() || f.Age == l.Age() && f.Twin
				ok := strings.HasPrefix(f.KinLabel, "Anh ") || strings.HasPrefix(f.KinLabel, "Chị ")
				if !older {
					ok = strings.HasPrefix(f.KinLabel, "Em ")
				}
				r.siblingsLabelled = r.siblingsLabelled && (ok || f.Twin)
			}
		}
		r.maxFriends = max(r.maxFriends, friends)
		if m := l.Money(); m.PartnerIncome > 0 && !m.HouseholdIncome {
			r.partnerPay = true
		}
		p := s.Pending()
		if p == nil || s.Stage() != engine.StageLife {
			return r
		}
		pick := p.Choices[0].ID
		switch p.EventID {
		case "fx_kin_marry":
			if p.Choices[0].Prospect == nil || p.Choices[1].Prospect != nil {
				t.Fatalf("seed %d: only the wedding option shows a prospect: %+v", seed, p.Choices)
			}
			r.prospect = *p.Choices[0].Prospect
		case "fx_kin_divorce":
			if r.partnerPay {
				pick, r.before = "divorce", l.Money().NetWorth
			}
		}
		out, err := s.Choose(pick)
		if err != nil {
			t.Fatal(err)
		}
		r.log = append(r.log, pick)
		switch pick {
		case "marry":
			r.spouse, _ = figureOf(s.Life(), content.RoleSpouse)
			r.wedWorth = s.Life().Money().NetWorth
		case "divorce":
			r.divorced, r.divorce = true, out[0].MoneyChange
			return r
		}
	}
	return r
}

func TestKinWorkProspectsAndSharedPurse(t *testing.T) {
	t.Parallel()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	c := fixtureBundle(t, files, os.DirFS("testdata/fixture-kin"))
	birth := engine.Birth{Year: 1950, Territory: "uk"}
	seed, ok := seedsearch.First(1, 200, func(seed uint64) bool {
		r := playKin(t, c, seed, birth)
		return r.divorced && r.before > r.wedWorth
	})
	if !ok {
		t.Fatal("no seed marries a working spouse, grows its net worth and divorces")
	}
	r := playKin(t, c, seed, birth)

	// The person shown on the wedding option is the person the Life marries, with an age and a work.
	if r.prospect.Name == "" || r.prospect.Name != r.spouse.BirthName.Display || r.prospect.Age != r.spouse.Age || r.prospect.WorkLabel == "" {
		t.Errorf("prospect %q (%d, %q) is not the spouse %q (%d)", r.prospect.Name, r.prospect.Age, r.prospect.WorkLabel, r.spouse.Name, r.spouse.Age)
	}
	// The ex takes half of what the net worth grew by since the wedding.
	if want := -0.5 * (r.before - r.wedWorth); math.Abs(r.divorce-want) > 1e-6*math.Abs(want) {
		t.Errorf("divorce took %.2f, want %.2f (net worth %.2f at the wedding, %.2f before)", r.divorce, want, r.wedWorth, r.before)
	}
	if r.maxFriends > c.Life.Figures.Kin.Friends.Max || r.oldFriends == 0 {
		t.Errorf("friends kept: at most %d (cap %d), old friends %d", r.maxFriends, c.Life.Figures.Kin.Friends.Max, r.oldFriends)
	}
	if !r.siblingsLabelled {
		t.Error("an elder sibling is not Anh/Chị or a younger one not Em")
	}

	// A replay of the choice log brings the same spouse.
	again, err := engine.ReplaySoul(c, seed, birth, r.log)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range again.Life().Figures() {
		if f.Role == content.RoleEx {
			names = append(names, f.Name)
		}
	}
	if len(names) != 1 || names[0] != r.spouse.Name {
		t.Errorf("replay: exes %v, want [%s]", names, r.spouse.Name)
	}

	// figures.work.dark_share: at 1 every job a Figure is drawn into is a dark or grey Occupation.
	files = shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	dark := fixtureBundle(t, files, os.DirFS("testdata/fixture-kin"))
	dark.Life.Figures.Work.DarkShare = 1
	s, err := engine.StartSoul(dark, seed, birth)
	if err != nil {
		t.Fatal(err)
	}
	working := 0
	for range 40 {
		s.AdvanceToDecision()
		if s.Stage() != engine.StageLife || s.Pending() == nil {
			break
		}
		for _, f := range s.Life().Figures() {
			if o := dark.Occupation(f.Work); f.Alive && o != nil {
				working++
				if o.Kind == "bright" {
					t.Fatalf("with dark_share 1, %s works as %s (%s)", f.Name, o.ID, o.Kind)
				}
			}
		}
		if _, err := s.Choose(s.Pending().Choices[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	if working == 0 {
		t.Error("no Figure held a dark or grey Occupation with dark_share 1")
	}
}
