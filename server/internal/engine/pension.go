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

// workInsured reports whether the Life's own work this year pays social insurance where only formal work is covered.
func (l *Life) workInsured() bool {
	return l.office.held() || l.work.job != nil && l.work.job.Insured()
}

// pensionShare is the retired Life's yearly pension in medians of the Territory-year: the contributory pension when
// it paid in long enough, else the social pension once of age, whichever is larger.
func (l *Life) pensionShare(year int) float64 {
	rule := l.retirement(year)
	if rule.Polity == "" {
		return 0
	}
	full, least := rule.Years()
	out := 0.0
	if l.insuredYears >= least {
		avg := 1.0
		if !rule.Flat {
			avg = l.insuredPay / float64(l.insuredYears)
		}
		out = rule.Pension * avg * min(1, float64(l.insuredYears)/float64(full)) * (1 - l.work.pensionCut)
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
