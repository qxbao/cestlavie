package engine

import (
	"os"
	"slices"
	"testing"

	"cestlavie/server/content"
)

// The household context `when` reads (ADR 0013) follows the roster and the facts: a wedding makes the
// partner a spouse, a divorce-style fact moves a parent out, an adult no longer shares a roof with parents.
//
// White-box on purpose (as in potion_internal_test.go): reaching each household state through the public API
// takes a long scripted Life; the roster is set directly and the derived view is read through env().
func TestHouseholdContextFollowsRosterAndFacts(t *testing.T) {
	t.Parallel()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := StartSoul(c, 1, Birth{Year: 1975, Territory: "uk"})
	if err != nil {
		t.Fatal(err)
	}
	l := s.Life()
	l.figures = []Figure{
		{Role: content.RoleMother, Alive: true}, {Role: content.RoleFather, Alive: true},
		{Role: content.RolePartner, Alive: true}, {Role: content.RoleChild, Alive: true, Age: 3},
	}
	home := l.env().Home
	if home.Partner != "dating" || home.Parents != 2 || home.ChildrenHere != 1 {
		t.Fatalf("child with parents, dating a partner: %+v", home)
	}

	l.figures[2].Role = content.RoleSpouse // the wedding
	l.setFacts(&content.FactHook{SetValues: map[string]string{"lives_with": "mother"}})
	home = l.env().Home
	if home.Partner != "spouse" || home.Parents != 1 || slices.Contains(home.With, content.RoleFather) {
		t.Fatalf("spouse, father moved out: %+v", home)
	}

	l.setFacts(&content.FactHook{SetValues: map[string]string{"children_live_with": "ex"}})
	if home = l.env().Home; home.ChildrenHere != 0 {
		t.Fatalf("children live with the ex: %+v", home)
	}
}
