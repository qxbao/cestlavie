package engine

import (
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// Social insurance (ADR 0034): a year of work pays in when the Polity has a pension system that year and covers the
// work (an insured Occupation or an Office; any work where the system covers everyone). The pension follows the
// insured pay and the years paid in; a Life without enough years gets only the social pension, if any.

// payIn records one year of social insurance at pay (the year's pay in median incomes), if the year is covered.
func (l *Life) payIn(pay float64, insured bool) {
	rule := l.retirement(l.year)
	if l.insuredYear == l.year || rule.Polity == "" || !(insured || rule.Covers == content.CoversAll) {
		return // a year pays in once, however often its money is opened again
	}
	l.insuredYear = l.year
	l.insuredYears++
	l.insuredPay += pay
}

// pensionShare is the retired Life's yearly pension in medians of the Territory-year: the contributory pension when
// it paid in long enough, else the social pension once of age, whichever is larger. The contributory pension is paid
// by the system it was earned in: its rule and median are those of the Territory the Life retired in (pensionTerr),
// converted into the current Territory's medians when the Life has moved since; the social pension is the current
// Territory's own (ADR 0034).
func (l *Life) pensionShare(year int) float64 {
	rule := l.retirement(year)
	earned := rule
	scale := 1.0
	if t := l.pensionTerr; t != nil && t != l.terr {
		earned = l.retirementIn(t, year)
		scale = economyAt(t, year, l.worldLine).market().medianIncome /
			economyAt(l.terr, year, l.worldLine).market().medianIncome
	}
	out := 0.0
	if earned.Polity != "" {
		full, least := earned.Years()
		if l.insuredYears >= least {
			avg := 1.0
			if !earned.Flat {
				avg = l.insuredPay / float64(l.insuredYears)
			}
			out = earned.Pension * avg * min(1, float64(l.insuredYears)/float64(full)) * (1 - l.work.pensionCut) * scale
		}
	}
	if rule.Social > 0 && year-l.birthYear >= rule.SocialAge {
		out = max(out, rule.Social)
	}
	return out
}

// noPensionLine is the ledger line of a Life that retires without a contributory pension ("" when it has one).
func (l *Life) noPensionLine() string {
	rule := l.retirement(l.year)
	_, least := rule.Years()
	text := l.c.Life.LateLife.Retirement.NoPensionText
	if rule.Polity == "" || l.insuredYears >= least || text == "" {
		return ""
	}
	return strings.NewReplacer("{years}", strconv.Itoa(l.insuredYears), "{min}", strconv.Itoa(least)).Replace(text)
}
