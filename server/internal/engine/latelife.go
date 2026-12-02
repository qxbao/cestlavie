package engine

import (
	"math"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// Late life (ADR 0013 decision 6): the conditions the retirement, elder-care, will and pocket-money cards read,
// the `retire` outcome hook, the yearly upkeep of facts, and the will that shapes the estate. The rates are
// content data (life.yml `late_life`, facts.yml `upkeep`).

// parentCareFact says how the Life looks after its aged parents; "together" puts them under its roof.
const parentCareFact = "parent_care"

// setLateEnv fills the late-life conditions of the environment.
func (l *Life) setLateEnv(env *content.Env) {
	env.Retired = l.work.retired
	rule := l.retirement(env.Year)
	env.RetireAge, env.Pension = rule.Age, rule.Polity != ""
	if _, least := rule.Years(); env.Pension && l.insuredYears >= least {
		env.PensionDue = true
	}
	env.EarlyAge = env.RetireAge - l.c.Life.LateLife.Retirement.EarlyYears
	env.InCare = l.facts[content.FactInCare] != ""
	if median := l.market.medianIncome; median > 0 {
		env.Savings, env.Debt = max(0, l.money.Savings)/median, l.money.Debt/median
	}
	env.CareCost = l.careCostAt(env.Year)
	for _, f := range l.figures {
		if !f.Alive {
			continue
		}
		switch f.Role {
		case content.RoleMother, content.RoleFather:
			env.OldestParent = max(env.OldestParent, f.Age)
		case content.RoleChild:
			if f.Age >= adultAge {
				env.GrownChildren++
				env.ChildBond = max(env.ChildBond, f.Attachment)
			}
		}
	}
}

// hookRetire applies a `retire` outcome hook. A retirement before the legal age costs part of the pension (the
// whole cut when chosen, a share of it when forced); part-time work keeps the job at a share of the pay.
func (l *Life) hookRetire(mode string, e *Entry) {
	if mode == "" || l.work.retired {
		return
	}
	terms := l.c.Life.LateLife.Retirement
	if mode == content.RetirePartTime {
		if l.work.job != nil {
			l.work.partTime = true
		}
		return
	}
	cut := terms.PensionCut(l.retirement(l.year).Age-l.Age(), mode == content.RetireForced)
	l.work = employment{retired: true, pensionCut: cut, lastJob: l.work.job, lastRank: l.work.rank}
	l.pensionTerr = l.terr
	l.plans = append(l.plans, plan{event: content.MilestoneRetired, year: l.year + 1})
	if line := l.noPensionLine(); line != "" {
		e.Text += " " + line
	} else if cut > 0 && terms.CutText != "" {
		e.Text += " " + strings.ReplaceAll(terms.CutText, "{cut}", strconv.Itoa(int(math.Round(cut*100))))
	}
}

// applyFactUpkeep takes the yearly cost of the facts the Life holds (the care of an aged parent, a place in a
// care home) off its income, like the cost of a lifestyle setting.
func (l *Life) applyFactUpkeep() {
	if len(l.facts) == 0 || l.atHome() {
		return
	}
	for _, def := range l.c.Facts.Facts {
		value, set := l.facts[def.ID]
		if !set {
			continue
		}
		cost, while := def.UpkeepOf(value)
		if cost <= 0 {
			continue
		}
		alive := len(while) == 0
		for _, role := range while {
			alive = alive || l.hasAlive(role)
		}
		if alive {
			l.money.YearlyIncome -= cost * l.market.medianIncome
		} else if len(while) > 0 { // the care ends with the last of those it was for (2026-12-02 playtest: "Cha mẹ
			// sống cùng bạn" stayed on the record years after the mother died)
			l.setFacts(&content.FactHook{Clear: []string{def.ID}})
		}
	}
}

// willOption is the will the Life made, nil without one.
func (l *Life) willOption() *content.WillOption {
	id, ok := l.facts[content.FactWill]
	if !ok {
		return nil
	}
	return l.c.Life.LateLife.Will.Option(id)
}

// estateShares splits the net estate among the heirs: what a will sets aside first (the spouse, the child the
// Life is closest to, a cause), the rest in equal parts, which is also the whole rule without a will. It returns
// the share of each heir by roster index and the share left to a cause.
func (l *Life) estateShares(estate float64, heirs []int, will *content.WillOption) (shares map[int]float64, cause float64) {
	shares = make(map[int]float64, len(heirs))
	rest := estate
	if will != nil {
		cause = estate * will.Cause
		rest -= cause
		if will.Spouse > 0 {
			if i := l.firstAlive(content.RoleSpouse); i >= 0 {
				shares[i] += estate * will.Spouse
				rest -= estate * will.Spouse
			}
		}
		if will.Favoured > 0 {
			favoured := -1
			for _, i := range heirs {
				if l.figures[i].Role == content.RoleChild && (favoured < 0 || l.figures[i].Attachment > l.figures[favoured].Attachment) {
					favoured = i
				}
			}
			if favoured >= 0 {
				shares[favoured] += estate * will.Favoured
				rest -= estate * will.Favoured
			}
		}
	}
	for _, i := range heirs {
		shares[i] += rest / float64(len(heirs))
	}
	return shares, cause
}

// willEntries are the ledger lines of a will at death: who received what share of the estate.
func (l *Life) willEntries(will *content.WillOption, estate float64, heirs []int, shares map[int]float64, cause float64) []Entry {
	if will == nil || estate <= 0 {
		return nil
	}
	terms := l.c.Life.LateLife.Will
	pct := func(v float64) string { return strconv.Itoa(int(math.Round(100 * v / estate))) }
	var entries []Entry
	for _, i := range heirs {
		text := strings.ReplaceAll(strings.ReplaceAll(terms.ReceivedText, "{name}", l.figures[i].Name), "{pct}", pct(shares[i]))
		entries = append(entries, Entry{EventID: "will_received", Text: text, Kind: KindSystem, Tone: content.TonePlain})
	}
	if cause > 0 {
		text := strings.ReplaceAll(will.CauseText, "{pct}", pct(cause))
		entries = append(entries, Entry{EventID: "will_cause", Text: text, Kind: KindSystem, Tone: content.ToneGood})
		l.deeds = append(l.deeds, Deed{Year: l.year, Age: l.Age(), Kind: "charity", EventID: "will"})
	}
	return entries
}

// careCostCache holds the care_cost env map of one Territory and year; the map is shared, never written after.
type careCostCache struct {
	terr string
	year int
	cost map[string]float64
}

// careCostAt is the yearly cost of each illness care in the Life's Territory and the year, in years of the median
// income after the discounts of public health care.
func (l *Life) careCostAt(year int) map[string]float64 {
	il := &l.c.Life.Illness
	if len(il.Care) == 0 {
		return nil
	}
	if c := &l.careCost; c.cost != nil && c.terr == l.terr.ID && c.year == year {
		return c.cost
	}
	mult := il.CostMult(l.terr.ID, year)
	cost := make(map[string]float64, len(il.Care))
	for _, c := range il.Care {
		cost[c.ID] = c.Cost * mult
	}
	l.careCost = careCostCache{terr: l.terr.ID, year: year, cost: cost}
	return cost
}

// faithLine is the sentence a Conversion adds to its outcome ("" when life.yml names no line for the Faith).
func (l *Life) faithLine(faith string) string {
	sl := l.c.Life.SystemLines
	if sl == nil || sl.Faith.Text == "" || sl.Faith.Names[faith] == "" {
		return ""
	}
	return " " + strings.ReplaceAll(sl.Faith.Text, "{dao}", sl.Faith.Names[faith])
}
