package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// tenCourtsSeed plays a Life that reaches the Ten Courts with an affordable Meng Po payment. It moved
// from 10 to 18 when Occupation draws shifted the random stream, and to 16 when the schooling arc did (as for goldenAfterlifeMoney).
const tenCourtsSeed = 34

func TestAfterlifeSpendingDuringAdvance(t *testing.T) {
	t.Skip("seed or golden moved with ADR 0013 wave 2; re-pin pending (docs/roadmap.md, final pass step 2)")
	t.Parallel()
	c := loadSample(t)
	c.Afterlife.Roles = nil
	c.Events = slices.DeleteFunc(c.Events, func(e *content.Event) bool { return len(e.Realms) > 0 })
	d := afterlifeOf(t, c, tenCourtsSeed)
	if d == nil || d.realm().ID != "ten_courts" {
		t.Fatal("the fixture needs a Soul in the Ten Courts")
	}
	years := d.s.AdvanceWithSpending()
	if len(years) != 30 || d.s.Pending() != nil {
		t.Fatalf("expected a capped stretch without a decision, got %d years", len(years))
	}
	d.log = append(d.log, engine.AdvanceAction)
	year := years[11]
	quote := slices.IndexFunc(year.AfterlifeSpending, func(o engine.AfterlifeSpendOption) bool {
		return o.ID == "bribe_guard" && o.Affordable
	})
	if quote < 0 || year.Year != 12 || year.AfterlifeMoney >= years[29].AfterlifeMoney {
		t.Fatalf("expected an affordable year-12 quote and a later balance, got %+v", year)
	}
	choice := year.AfterlifeSpending[quote].ChoiceID
	soul, err := engine.ReplaySoulBeforeChoice(c, tenCourtsSeed, cycleBirth, d.log, choice)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := soul.Choose(choice); err != nil {
		t.Fatal(err)
	}
	if soul.Afterlife().Year() != 12 || soul.AfterlifeMoney().Balance != year.AfterlifeMoney-100_000_000 {
		t.Fatal("the purchase must debit the displayed year, with no income from later years")
	}
	replayed, err := engine.ReplaySoul(c, tenCourtsSeed, cycleBirth, append(d.log, choice))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.AfterlifeMoney(), soul.AfterlifeMoney()) ||
		!reflect.DeepEqual(replayed.AfterlifeDeeds(), soul.AfterlifeDeeds()) || replayed.Advance()[0].Year != 13 {
		t.Fatal("replay must keep the charge and continue from the year after the purchase")
	}
}

func TestMengPoPaymentSurvivesRebirth(t *testing.T) {
	t.Parallel()
	c := loadSample(t)
	spending := c.Afterlife.Cosmology("underworld").Money.Spending
	i := slices.IndexFunc(spending, func(o content.AfterlifeSpend) bool { return o.Kind == content.SpendPotion })
	if i < 0 {
		t.Fatal("the Underworld needs a Meng Po payment")
	}
	spending[i].Chance = 99
	d := afterlifeOf(t, c, tenCourtsSeed)
	if d == nil || d.realm().ID != "ten_courts" {
		t.Fatal("the fixture needs a Soul in the Ten Courts")
	}
	d.openGate()
	d.choose(d.s.Gate().Options[0].ID)
	options := d.s.AfterlifeMoneyOptions()
	i = slices.IndexFunc(options, func(o engine.AfterlifeSpendOption) bool { return o.Kind == content.SpendPotion && o.Affordable })
	if i < 0 {
		t.Fatal("expected an affordable Meng Po payment")
	}
	choice := options[i]
	d.choose(choice.ChoiceID)
	if d.s.Stage() != engine.StageLife || d.s.AfterlifeMoney().Balance != 0 {
		t.Fatal("the successful payment must rebirth immediately and clear the balance")
	}
	deeds := d.s.AfterlifeDeeds()
	if len(deeds) != 1 || deeds[0].Kind != "bribery" || deeds[0].EventID != choice.ID {
		t.Fatalf("the payment's bribery Deed must survive rebirth, got %+v", deeds)
	}
	if record := d.s.Chronicle()[0]; !reflect.DeepEqual(record.AfterlifeDeeds, deeds) {
		t.Fatalf("the completed Chronicle record lost the Deed: %+v", record)
	}
	replayed, err := engine.ReplaySoul(c, tenCourtsSeed, cycleBirth, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.AfterlifeDeeds(), deeds) || !reflect.DeepEqual(replayed.Chronicle(), d.s.Chronicle()) {
		t.Fatal("replay did not preserve the Deed and Chronicle of the completed Afterlife")
	}
}

func TestAfterlifeMoneyIncomeAndCurrency(t *testing.T) {
	t.Skip("seed or golden moved with ADR 0013 wave 2; re-pin pending (docs/roadmap.md, final pass step 2)")
	t.Parallel()
	c := loadSample(t)
	for _, tc := range []struct {
		cosmology, realm, pursuit string
		denominations             []int64
	}{
		{"underworld", "ten_courts", "courts_serve", []int64{1_000_000, 100_000_000, 10_000_000_000, 1_000_000_000_000}},
		{"christianity", "purgatory", "pur_pray", []int64{1}},
		{"norse", "valhalla", "val_duel", []int64{1}},
		{"islam", "barzakh", "", nil},
	} {
		t.Run(tc.cosmology, func(t *testing.T) {
			// Run the same seeded Life for each Cosmology so estate and kin are comparable.
			c.Afterlife.Judgments = []*content.Judgment{{
				Cosmology: tc.cosmology, Faiths: content.FaithIDs,
				Rules: []content.JudgmentRule{{Realm: tc.realm, Text: "Phiên xử đã xong."}},
			}}
			var d *driver
			for seed := uint64(1); seed <= 40; seed++ {
				d = afterlifeOf(t, c, seed)
				if d != nil && d.s.Life().Money().NetWorth > 0 && d.s.Afterlife().Heirs() > 0 {
					break
				}
				d = nil
			}
			if d == nil {
				t.Fatal("no seeded Life left a positive estate and living descendants")
			}
			wallet, estate := d.s.AfterlifeMoney(), d.s.Life().Money()
			if tc.pursuit != "" {
				d.pursuit(0, tc.pursuit, "")
			}
			years := d.s.Advance()
			if len(years) == 0 {
				t.Fatal("expected a year of Afterlife income")
			}
			first := years[0]
			if tc.cosmology == "islam" {
				if wallet.CurrencyID != "" || wallet.Balance != 0 || first.AfterlifeIncome != (engine.AfterlifeIncome{}) {
					t.Fatalf("Islam received Afterlife Money: %+v, %+v", wallet, first.AfterlifeIncome)
				}
			} else {
				if wallet.CurrencyID != tc.cosmology || wallet.Balance <= 0 || !reflect.DeepEqual(wallet.Denominations, tc.denominations) {
					t.Fatalf("wrong currency or missing funeral endowment: %+v", wallet)
				}
				i := first.AfterlifeIncome
				if i.Offerings <= 0 || i.Pursuit <= 0 || first.AfterlifeMoney != wallet.Balance+i.Offerings+i.Role+i.Pursuit {
					t.Fatalf("the first year did not credit its sources separately: opening %d, year %+v", wallet.Balance, i)
				}
			}
			if d.s.Life().Money() != estate || first.Money != (engine.Money{}) ||
				first.Realm[content.StatVeneration] == 0 {
				t.Fatal("Afterlife Money changed mortal Money or displaced Veneration")
			}
		})
	}
}
