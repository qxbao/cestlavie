package engine_test

import (
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
	"cestlavie/server/internal/seedsearch"
)

// tenCourts plays the lowest seed whose Life (with a family, see afterlifeOf) is judged into the Ten Courts, leaves
// heirs behind and an estate whose funeral rite pays for Meng Po's soup (1,000,000,000 in Underworld money).
func tenCourts(t *testing.T, c *content.Bundle) (*driver, uint64) {
	t.Helper()
	in := func(seed uint64) *driver {
		if d := afterlifeOf(t, c, seed); d != nil && d.realm().ID == "ten_courts" && d.s.Afterlife().Heirs() > 0 &&
			d.s.AfterlifeMoney().Balance >= 1_000_000_000 {
			return d
		}
		return nil
	}
	seed, ok := seedsearch.First(1, 60, func(seed uint64) bool { return in(seed) != nil })
	if !ok {
		t.Fatal("no fixture Soul enters the Ten Courts with heirs")
	}
	return in(seed), seed
}

func TestAfterlifeSpendingDuringAdvance(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	c.Afterlife.Roles = nil
	courts := c.Afterlife.Realm("ten_courts") // no Offer interrupts the stretch this test measures
	courts.Moves, courts.Rebirth.After = nil, 1000
	d, seed := tenCourts(t, c)
	years := d.s.AdvanceWithSpending()
	if len(years) != 30 || d.s.Pending() != nil {
		t.Fatalf("expected a capped stretch without a decision, got %d years, pending %+v", len(years), d.s.Pending())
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
	soul, err := engine.ReplaySoulBeforeChoice(c, seed, cycleBirth, d.log, choice)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := soul.Choose(choice); err != nil {
		t.Fatal(err)
	}
	if soul.Afterlife().Year() != 12 || soul.AfterlifeMoney().Balance != year.AfterlifeMoney-100_000_000 {
		t.Fatal("the purchase must debit the displayed year, with no income from later years")
	}
	replayed, err := engine.ReplaySoul(c, seed, cycleBirth, append(d.log, choice))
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
	c := loadFixture(t)
	spending := c.Afterlife.Cosmology("underworld").Money.Spending
	i := slices.IndexFunc(spending, func(o content.AfterlifeSpend) bool { return o.Kind == content.SpendPotion })
	if i < 0 {
		t.Fatal("the Underworld needs a Meng Po payment")
	}
	spending[i].Chance = 99
	d, seed := tenCourts(t, c)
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
	replayed, err := engine.ReplaySoul(c, seed, cycleBirth, d.log)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(replayed.AfterlifeDeeds(), deeds) || !reflect.DeepEqual(replayed.Chronicle(), d.s.Chronicle()) {
		t.Fatal("replay did not preserve the Deed and Chronicle of the completed Afterlife")
	}
}

func TestAfterlifeMoneyIncomeAndCurrency(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	judge := func(cosmology, realm string) {
		c.Afterlife.Judgments = []*content.Judgment{{
			Cosmology: cosmology, Faiths: content.FaithIDs,
			Rules: []content.JudgmentRule{{Realm: realm, Text: "Phiên xử đã xong."}},
		}}
	}
	// The Life leaves living descendants and an estate worth at least a median year, the scale of a funeral rite
	// that endows even the coarsest currency (one Norse gold ring); the Underworld endows 10^9 for it.
	judge("underworld", "ten_courts")
	seed, ok := seedsearch.First(1, 60, func(seed uint64) bool {
		d := afterlifeOf(t, c, seed)
		return d != nil && d.s.Life().Money().NetWorth > 0 && d.s.Afterlife().Heirs() > 0 && d.s.AfterlifeMoney().Balance >= 1_000_000_000
	})
	if !ok {
		t.Fatal("no seeded Life left an estate and living descendants")
	}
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
			judge(tc.cosmology, tc.realm)
			d := afterlifeOf(t, c, seed)
			if d == nil {
				t.Fatal("the seeded Life dissolved")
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

// A declined rebirth Offer counts toward the forced Gate; the ease spend takes it back (ADR 0022).
func TestEaseTakesBackADeclinedRebirthOffer(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	c.Afterlife.Roles = nil
	c.Afterlife.Realm("ten_courts").Moves = nil // only the rebirth Offer comes
	spending := c.Afterlife.Cosmology("underworld").Money.Spending
	i := slices.IndexFunc(spending, func(o content.AfterlifeSpend) bool { return o.Kind == content.SpendEase && o.Realm == "ten_courts" })
	if i < 0 {
		t.Fatal("the Ten Courts need an ease spend")
	}
	spending[i].Chance = 99
	d, _ := tenCourts(t, c)
	for n := 0; n < 100 && d.s.Stage() == engine.StageAfterlife && d.s.Afterlife().Offers().Refusals == 0; n++ {
		d.tick(d.realm().DefaultPursuit().ID, 1) // the driver declines the Offer
	}
	if got := d.s.Afterlife().Offers().Refusals; got != 1 {
		t.Fatalf("one declined rebirth Offer counts once, got %d", got)
	}
	j := slices.IndexFunc(d.s.AfterlifeMoneyOptions(), func(o engine.AfterlifeSpendOption) bool { return o.ID == spending[i].ID })
	if j < 0 {
		t.Fatal("the ease spend is quoted once an Offer was declined")
	}
	d.choose(d.s.AfterlifeMoneyOptions()[j].ChoiceID)
	if got := d.s.Afterlife().Offers().Refusals; got != 0 {
		t.Fatalf("the ease spend takes the decline back, %d left", got)
	}
}
