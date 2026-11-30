package engine_test

import (
	"math"
	"reflect"
	"testing"

	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

func TestDebtChoicesReplay(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	birth := engine.Birth{Year: 1900, Territory: "uk"}
	// The lowest seed whose Life, borrowing at the first offer and taking the first option elsewhere, meets the
	// repayment card before 30 (ADR 0014: no seed pinned on shipped content).
	seed, ok := seedsearch.First(1, 400, func(seed uint64) bool {
		d := newDriver(t, c, seed, birth)
		offered := false
		for d.s.Stage() == engine.StageLife && d.s.Life().Age() < 30 {
			d.s.Advance()
			p := d.s.Pending()
			if d.s.Stage() != engine.StageLife || p == nil {
				return false
			}
			switch p.EventID {
			case "loan_offer":
				offered = true
				d.choose("money:borrow:family")
			case "loan_due":
				return offered
			default:
				d.choose(p.Choices[0].ID)
			}
		}
		return false
	})
	if !ok {
		t.Fatal("no seed meets a loan offer and its repayment before 30")
	}
	for _, action := range []string{"repay", "seizure", "flight", "work", "dark_creditors", "prison"} {
		t.Run(action, func(t *testing.T) {
			d := newDriver(t, c, seed, birth)
			var principal float64
			for d.s.Stage() == engine.StageLife && d.s.Life().Age() < 30 {
				d.s.Advance()
				p := d.s.Pending()
				if d.s.Stage() != engine.StageLife || p == nil {
					break
				}
				switch p.EventID {
				case "loan_offer":
					before := d.s.Life().Money()
					d.choose("money:borrow:family")
					after := d.s.Life().Money()
					principal = after.Debt
					if after.NetWorth != before.NetWorth || after.Savings <= before.Savings || after.Debt <= 0 {
						t.Fatalf("borrowing failed to add equal cash and debt: before %+v, after %+v", before, after)
					}
				case "loan_due":
					before := d.s.Life().Money()
					if math.Abs(before.Debt/principal-1.08243216) > 1e-9 {
						t.Fatalf("four years of 2%% interest: due %g on principal %g", before.Debt, principal)
					}
					d.choose("money:" + action)
					after := d.s.Life().Money()
					if after.Debt > before.Debt || action != "work" && action != "dark_creditors" && after.Debt != 0 {
						t.Fatalf("%s did not resolve the debt: before %+v, after %+v", action, before, after)
					}
					if action == "dark_creditors" {
						// The opening payment takes 85% of the loan when there is enough cash.
						want := before.Debt - min(before.Savings, 0.85*before.Debt)
						if after.Debt <= 0 || math.Abs(after.Debt-want) > 1e-8 || after.NetWorth != before.NetWorth {
							t.Fatalf("the debt should pass to the new creditors after the opening payment: before %+v, after %+v", before, after)
						}
					}
					r, err := engine.ReplaySoul(c, seed, birth, d.log)
					if err != nil {
						t.Fatal(err)
					}
					sameState := r.Life().Money() == after && r.Life().Stats() == d.s.Life().Stats()
					years := d.s.Advance()
					if !sameState || !reflect.DeepEqual(r.Advance(), years) {
						t.Fatal("the debt choices did not replay exactly")
					}
					if action == "work" && (len(years) == 0 || years[0].Money.Debt >= after.Debt || years[0].Money.Budget.DebtPayment <= 0) {
						t.Fatal("working off the debt must withhold income and reduce the outstanding balance")
					}
					if action == "dark_creditors" {
						followUp := d.s.Pending()
						due := d.s.Life().Money()
						if followUp == nil || followUp.EventID != "loan_due" || followUp.Text == p.Text ||
							due.Year != after.Year+1 || math.Abs(due.Debt/after.Debt-1.3) > 1e-9 {
							t.Fatalf("dark creditors must collect again the following year with 30%% interest: card %+v, Money %+v", followUp, due)
						}
					}
					return
				default:
					d.choose(p.Choices[0].ID)
				}
			}
			t.Fatal("the Life did not receive an offer and a repayment decision")
		})
	}
}
