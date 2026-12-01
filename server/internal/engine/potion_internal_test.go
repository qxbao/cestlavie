package engine

import (
	"os"
	"slices"
	"testing"

	"cestlavie/server/content"
)

// Refusing Meng Po's soup is never free (review 01M89QE8WE762CJ5DMN93JCBV3.1): with three Imprints held,
// the refusal's cost arrives at the drop-one scene (a full hand is five since ADR 0030), where it is not offered and cannot be chosen.
//
// White-box on purpose (an exception to ADR 0004's seam-only rule): reaching a full Imprint hand at a
// potion Gate through the public API needs several scripted Lives through the real Underworld content,
// which would make this test long and brittle. The state is set directly; the decisions go through Choose.
func TestRefusingTheSoupCostsAnImprintEvenWhenFull(t *testing.T) {
	t.Parallel()
	c, err := content.Load(os.DirFS("../../../content"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := StartSoul(c, 1, Birth{Year: 1900, Territory: "vietnam_south"})
	if err != nil {
		t.Fatal(err)
	}
	s.after = startAfterlife(c, 1, "ten_courts", 40, afterIn{})
	if s.after.cosmo.Potion == nil {
		t.Fatal("the Underworld must have Meng Po's soup")
	}
	r := c.Afterlife.Realm("ten_courts")
	if len(r.Gate) == 0 {
		t.Fatal("the Ten Courts must offer rebirth options")
	}
	s.rebirth, s.grng = &r.Gate[0], newRand(1) // the option taken at the Gate, before the potion
	s.imprints = []HeldImprint{{ID: "scar", Left: 2}, {ID: "oath", Left: 2}, {ID: "hungry_gnaw", Left: 2}, {ID: "asura_fury", Left: 2}, {ID: "grievance", Left: 2}}
	s.stage = StagePotion

	if _, err := s.Choose(ChoiceRefuse); err != nil {
		t.Fatal(err)
	}
	cost := c.Afterlife.Cosmology("underworld").Potion.Refuse.Imprint
	if s.Stage() != StageImprint || s.Arriving() != cost {
		t.Fatalf("a full hand must stop at the drop-one scene with the cost arriving, got stage %s, arriving %q", s.Stage(), s.Arriving())
	}
	if slices.ContainsFunc(s.Pending().Choices, func(o ChoiceOption) bool { return o.ID == cost }) {
		t.Fatalf("the cost must not be offered for dropping: %+v", s.Pending().Choices)
	}
	if _, err := s.Choose(cost); err == nil {
		t.Fatal("dropping the cost must be rejected")
	}
	if _, err := s.Choose("scar"); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(s.Imprints(), func(h HeldImprint) bool { return h.ID == cost }) || s.Memory() == 0 {
		t.Fatalf("the memory is kept only with its cost held: memory %d, %+v", s.Memory(), s.Imprints())
	}
}
