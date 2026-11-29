package engine_test

import (
	"math"
	"slices"
	"testing"
	"testing/fstest"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// lateLifeSandbox runs on the shipped rules with one forcing card of the test as the whole catalogue of draws (a
// fixture, ADR 0014): no shipped card can change the family or the will the card sets up.
func lateLifeSandbox(t *testing.T, card string) *content.Bundle {
	t.Helper()
	files := shippedContent(t)
	for name := range milestoneFiles {
		delete(files, name)
	}
	b := fixtureBundle(t, files, fstest.MapFS{"events/test_late_life.yml": &fstest.MapFile{Data: []byte(card)}})
	b.Life.EventChance = 1
	return b
}

// A will splits the estate as chosen: the child the Life is closest to gets the favoured share first and the rest
// goes in equal parts among the heirs, and the ledger of the death year names who received what.
func TestWillSplitsTheEstateAsChosen(t *testing.T) {
	t.Parallel()
	c := lateLifeSandbox(t, `- id: test_family_and_will
  status: draft
  title: Thử di chúc
  text: Một thẻ thử.
  when: age >= 30
  weight: 1000000
  once: true
  outcomes:
    - weight: 1
      text: Bạn có gia đình và để lại di chúc.
      effects: { money: 20 }
      figures: [{ role: spouse, attachment: 60 }, { role: child, attachment: 90 }, { role: child, attachment: 40 }]
      facts: { set_values: { will: home_to_one } }
`)
	for seed := uint64(1); seed <= 30; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1960, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		years := live(t, l)
		estate := l.Money().NetWorth
		var heirs, children []engine.Figure
		for _, f := range l.Figures() {
			if f.Alive && (f.Role == content.RoleSpouse || f.Role == content.RoleChild) {
				heirs = append(heirs, f)
			}
			if f.Alive && f.Role == content.RoleChild {
				children = append(children, f)
			}
		}
		if estate <= 0 || len(children) < 2 {
			continue // the estate was spent, or a child died first: look at another Life
		}
		favoured := slices.MaxFunc(children, func(a, b engine.Figure) int { return a.Attachment - b.Attachment })
		// home_to_one sets aside 40% for the closest child; the other 60% is shared equally by every heir.
		equal := 0.6 * estate / float64(len(heirs))
		for _, f := range heirs {
			want := equal
			if f.ID == favoured.ID {
				want += 0.4 * estate
			}
			if math.Abs(f.InheritedMoney-want) > 1e-6*estate {
				t.Fatalf("seed %d: %s (%s) inherited %g of an estate of %g, want %g", seed, f.Name, f.Role, f.InheritedMoney, estate, want)
			}
		}
		var lines int
		for _, e := range years[len(years)-1].Entries {
			if e.EventID == "will_received" {
				lines++
			}
		}
		if lines != len(heirs) {
			t.Fatalf("seed %d: the death year names %d heirs, want %d", seed, lines, len(heirs))
		}
		return
	}
	t.Fatal("no Life left an estate to a spouse and two children")
}

// A Life that borrows far past its credit cap climbs the ladder (cutting back, then garnishment) until the debt card
// offers bankruptcy; the court clears the debt, and no lender will lend to it afterwards.
func TestDebtPastTheCapEndsInBankruptcyAndALockout(t *testing.T) {
	t.Parallel()
	c := lateLifeSandbox(t, `- id: test_ruinous_year
  status: draft
  title: Thử phá sản
  text: Một thẻ thử.
  when: age >= 24
  weight: 1000000
  once: true
  outcomes:
    - weight: 1
      text: Bạn chi nhiều hơn số tiền đang có.
      effects: { money: -8 }
- id: test_quiet_year
  status: draft
  title: Một năm yên ả
  text: Một thẻ thử, để xem trước khi phá sản có ai cho vay không.
  when: age == 21
  weight: 1000000
  once: true
  choices:
    - id: go_on
      label: Sống tiếp
      outcomes:
        - weight: 1
          text: Năm ấy trôi qua êm đềm.
- id: test_after_court
  status: draft
  title: Sau phiên tòa
  text: Một thẻ thử, để xem sau khi phá sản có ai cho vay không.
  when: facts.bankrupt
  salience: passage
  weight: 1
  once: true
  choices:
    - id: go_on
      label: Sống tiếp
      outcomes:
        - weight: 1
          text: Năm ấy trôi qua lặng lẽ.
`)
	creditOffered := func(l *engine.Life) bool {
		return slices.ContainsFunc(l.Investments().Options, func(o engine.SpendOption) bool { return o.Kind == "assetcredit" })
	}
	for seed := uint64(1); seed <= 30; seed++ {
		l, err := engine.Start(c, seed, engine.Birth{Year: 1960, Territory: "usa"})
		if err != nil {
			t.Fatal(err)
		}
		var before, seen bool
		for l.Status() != engine.Dead {
			l.Advance()
			p := l.Pending()
			if p == nil {
				break
			}
			if !seen && l.Age() >= 20 {
				before, seen = creditOffered(l), true // the control: before the ruin a lender would deal with the Life
			}
			choice := p.Choices[0].ID
			if p.EventID == content.DebtDueID {
				choice = "money:work" // the work arrangement lasts until the creditors lose patience
				if slices.ContainsFunc(p.Choices, func(o engine.ChoiceOption) bool { return o.ID == "money:bankrupt" }) {
					choice = "money:bankrupt"
				}
			}
			if _, err := l.Choose(choice); err != nil {
				t.Fatal(err)
			}
			if choice != "money:bankrupt" {
				continue
			}
			if !before {
				t.Fatalf("seed %d: the Life could borrow on credit before the ruin, or the check proves nothing", seed)
			}
			if l.Money().Debt != 0 || !slices.ContainsFunc(l.Facts(), func(f engine.FactView) bool { return f.ID == "bankrupt" }) {
				t.Fatalf("seed %d: bankruptcy must clear the debt and record the fact: %+v", seed, l.Money())
			}
			court := l.Year()
			l.Advance() // the next stop after the court: no one lends while the lockout lasts
			if l.Status() == engine.Dead || l.Year() >= court+c.Life.Debt.Bankruptcy.LockoutYears {
				continue // the next card came after the lockout (or never): this Life proves nothing
			}
			if creditOffered(l) {
				t.Fatalf("seed %d: a lender dealt with a Life in its bankruptcy lockout", seed)
			}
			return
		}
	}
	t.Fatal("no Life reached the bankruptcy answer with a card inside its lockout")
}
