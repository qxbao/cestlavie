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
	for _, m := range b.Investment.CapitalMarkets {
		if len(m.Territories) == 0 || m.From < 1 || m.To != 0 && m.To < m.From || !(0 < m.Depth && m.Depth <= 1) || m.Note == "" {
			bad(fmt.Errorf("capital_markets needs Territories, from <= to, a depth in (0,1] and a note"))
		}
		for _, id := range m.Territories {
			if b.World != nil && b.World.Territory(id) == nil {
				bad(fmt.Errorf("capital_markets: unknown Territory %q", id))
			}
		}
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
	if r.MaxStakes < 1 || r.LeadingScale <= 1 || !stagesValid(r.Stages) || r.OfferSize < 2 || !positiveFinite(r.StaffPerScale) ||
		!(r.HireScale > 1) || !(r.ExpandFactor > 1) || !positiveFinite(r.ExpandCost) || !(0 < r.ProfitSmoothing && r.ProfitSmoothing <= 1) || r.ScaleValue < 0 || !(r.LimitedFrom >= 1) || !(r.ExpandMax > 1) || r.Locked.TooLarge == "" || !(0 <= r.ExpandShortfall && r.ExpandShortfall < 1) ||
		!(0 < r.ShrinkRecovery && r.ShrinkRecovery <= 1) || !positiveFinite(r.ShrinkClosure) || !(r.ShrinkFrom > 1) ||
		!(0 <= r.ExpandRefund && r.ExpandRefund <= 1) || !positiveFinite(r.ProfitMultiple) ||
		len(r.Expanded) == 0 || len(r.ExpandedShort) == 0 || len(r.Shrunk) == 0 || len(r.ForcedShrink) == 0 ||
		r.Failure.Debt < 0 || r.Failure.DebtText == "" || len(r.Failure.Bankrupt) == 0 || !(0 <= r.Layoff.Odds && r.Layoff.Odds <= 1) || len(r.Layoff.Lines) == 0 ||
		len(r.ClosedAfter.Good) == 0 || len(r.ClosedAfter.Hard) == 0 || len(r.ClosedAfter.Plain) == 0 || r.RefundText == "" ||
		r.Locked.ScaledThisYear == "" || r.Locked.NoSavings == "" || r.Locked.Smallest == "" || r.Locked.Pledged == "" ||
		r.Locked.NoLender == "" || r.Locked.InDebt == "" || r.Locked.StakesFull == "" || !ventureValid(&r.Venture) ||
		!(0 <= r.Manager.Fee && r.Manager.Fee < 1) || !(0 <= r.Manager.QualityCut && r.Manager.QualityCut < 1) ||
		r.Manager.Hired == "" || r.Manager.Returned == "" || !(r.Founder.Scale > 1) || r.Founder.Renown < 1 || r.Founder.Line == "" ||
		!positiveFinite(r.FirstYearClosure) || !positiveFinite(r.RecessionClosure) || !positiveFinite(r.LeadingClosure) ||
		!positiveFinite(r.StaffWage) || !positiveFinite(r.StaffCapacity) || !positiveFinite(r.PartTime) || r.PartTime > 1 ||
		!(0 < r.SellRate && r.SellRate <= 1) || !(0 < r.CloseRecovery && r.CloseRecovery <= 1) || !(0 < r.BorrowRatio && r.BorrowRatio < 1) ||
		r.ExperienceYears < 1 || r.RecessionDrop <= 0 || r.ExperienceCut < 0 || r.SkillCut < 0 || r.EducationCut < 0 ||
		!(0 < r.SmallSaleRate && r.SmallSaleRate <= r.SellRate) || r.SmallSaleTitle == "" || r.SmallSaleText == "" ||
		len(r.GoodYear) == 0 || len(r.HardYear) == 0 || len(r.FirstYearFailure) == 0 {
		bad(fmt.Errorf("business_rules is incomplete or out of range (stages from Scale 1 upward, every line and lock reason, shares in (0,1])"))
	}
}

// stagesValid reports whether the Scale bands start at 1 and rise strictly, each with a name.
func stagesValid(st []BusinessStage) bool {
	if len(st) == 0 || st[0].From != 1 {
		return false
	}
	for i, s := range st {
		if s.Name == "" || i > 0 && !(s.From > st[i-1].From) {
			return false
		}
	}
	return true
}

// ventureValid reports whether the Venture rules are complete: leaps with odds in (0,1) and factors above 1, shares
// and odds in range, and the ledger lines.
func ventureValid(v *VentureRules) bool {
	if len(v.Leaps) == 0 || len(v.Leaped) == 0 || len(v.Accepted) == 0 {
		return false
	}
	for _, l := range v.Leaps {
		if !(0 < l.Odds && l.Odds < 1) || !(l.Factor > 1) {
			return false
		}
	}
	in01 := func(x float64) bool { return 0 <= x && x <= 1 }
	return in01(v.NoMarketDepth) && in01(v.RecessionLeap) && positiveFinite(v.RecessionMultiple) && in01(v.RoundOdds) && in01(v.RecessionRound) &&
		in01(v.MinShare) && 0 < v.RoundShare && v.RoundShare < 1 && positiveFinite(v.RoundPremium) && v.RoundGrowth >= 1 &&
		in01(v.RoundDecay) && positiveFinite(v.RunwayClosure)
}
