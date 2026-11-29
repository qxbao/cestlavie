package content

import (
	"fmt"
	"math"
	"slices"
)

// checkLifestyle validates the Lifestyle settings and the shared Business rules.
func (b *Bundle) checkLifestyle(bad func(error), checkID func(kind, id, title string), checkEffects func(kind, id string, effects Effects)) {
	for gi := range b.Investment.Lifestyle {
		group := &b.Investment.Lifestyle[gi]
		checkID("lifestyle group", group.ID, group.Title)
		if group.Text == "" || group.Option(group.Default) == nil || len(group.Options) < 2 {
			bad(fmt.Errorf("lifestyle group %q needs text, two options and a default among them", group.ID))
		}
		for oi := range group.Options {
			option := &group.Options[oi]
			where := group.ID + "_" + option.ID
			checkID("lifestyle option", where, option.Title)
			checkEffects("lifestyle option", where, option.Effects)
			if option.Text == "" || option.Every < 0 || math.Abs(option.Cost) > 0.2 || option.Spread < 0 || math.Abs(option.Return) >= 1 ||
				option.Effects.Money != 0 {
				bad(fmt.Errorf("lifestyle option %q needs text, a cost within ±0.2, a nonnegative spread and every, and no money effect", where))
			}
			if option.Every == 0 {
				option.Every = 1
			}
			option.when = investmentCondition("lifestyle option", where, option.When, bad)
		}
		// The default may need something a Territory-year lacks (a bank), as long as another option is always there.
		if def := group.Option(group.Default); def != nil && def.When != "" && !slices.ContainsFunc(group.Options, func(o LifestyleOption) bool { return o.When == "" }) {
			bad(fmt.Errorf("lifestyle group %q needs an option that is always available when its default is not", group.ID))
		}
	}
	if c := b.Investment.Crisis; c.Inflation < 0 || c.MaxLoss < 0 || c.MaxLoss > 1 || c.Inflation == 0 && c.MaxLoss != 0 {
		bad(fmt.Errorf("crisis needs a positive inflation threshold and a max_loss within 0..1"))
	} else if s := c.Sustained; s.Inflation < 0 || s.Years < 0 || (s.Inflation == 0) != (s.Years == 0) || s.Years == 1 || s.Inflation >= c.Inflation && s.Years > 0 {
		bad(fmt.Errorf("crisis sustained needs an inflation below the crisis threshold and at least 2 years, or neither"))
	}
	if len(b.Investment.Businesses) == 0 {
		return
	}
	for _, ban := range b.Investment.BusinessBans {
		if len(ban.Territories) == 0 || ban.From > ban.To || ban.Note == "" {
			bad(fmt.Errorf("business_bans needs Territories, from <= to and a note"))
		}
		for _, id := range ban.Territories {
			if b.World != nil && b.World.Territory(id) == nil {
				bad(fmt.Errorf("business_bans: unknown Territory %q", id))
			}
		}
	}
	r := &b.Investment.BusinessRules
	if r.MaxStakes < 1 || r.LeadingSize < 2 || len(r.Stages) != r.LeadingSize || r.OfferSize < 2 || r.StaffPerSize < 1 ||
		!positiveFinite(r.FirstYearClosure) || !positiveFinite(r.RecessionClosure) || !positiveFinite(r.LeadingClosure) ||
		!positiveFinite(r.StaffWage) || !positiveFinite(r.StaffCapacity) || !positiveFinite(r.PartTime) || r.PartTime > 1 ||
		!(0 < r.SellRate && r.SellRate <= 1) || !(0 < r.CloseRecovery && r.CloseRecovery <= 1) || !(0 < r.BorrowRatio && r.BorrowRatio < 1) ||
		r.ExperienceYears < 1 || r.RecessionDrop <= 0 || r.ExperienceCut < 0 || r.SkillCut < 0 || r.EducationCut < 0 ||
		!(0 < r.SmallSaleRate && r.SmallSaleRate <= r.SellRate) || r.SmallSaleTitle == "" || r.SmallSaleText == "" ||
		len(r.GoodYear) == 0 || len(r.HardYear) == 0 || len(r.FirstYearFailure) == 0 {
		bad(fmt.Errorf("business_rules is incomplete or out of range (one stage name per size up to leading_size, lines, shares in (0,1])"))
	}
}
