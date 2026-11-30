package content

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ageConjunctRe matches one top-level conjunct of a `when` that bounds the age: `age >= 18`, `age < 40`…
var ageConjunctRe = regexp.MustCompile(`^age\s*(>=|>|<=|<)\s*(\d+)$`)

// ageWindow reads the age bounds a `when` sets in its top-level conjuncts (those joined by && outside any
// parentheses). A bound inside an || branch or a parenthesis is not read, so the window is never narrower than the
// condition; an unbounded side is 0 or MaxAge.
func ageWindow(when string) (lo, hi int) {
	lo, hi = 0, MaxAge
	for _, part := range topLevelConjuncts(when) {
		m := ageConjunctRe.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		switch m[1] {
		case ">=":
			lo = max(lo, n)
		case ">":
			lo = max(lo, n+1)
		case "<=":
			hi = min(hi, n)
		case "<":
			hi = min(hi, n-1)
		}
	}
	return lo, hi
}

// topLevelConjuncts splits an expression on the && that lie outside parentheses, brackets and quotes. An expression
// with a top-level || is one disjunction, so it is returned whole (and bounds nothing).
func topLevelConjuncts(expr string) []string {
	var parts []string
	depth, start := 0, 0
	var quote byte
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case depth == 0 && strings.HasPrefix(expr[i:], "||"):
			return []string{expr}
		case depth == 0 && strings.HasPrefix(expr[i:], "&&"):
			parts = append(parts, expr[start:i])
			start = i + 2
			i++
		}
	}
	return append(parts, expr[start:])
}

// checkPlanWindow reports a spend row open at ages where the card it plans can never come: the row's age window,
// moved on by in_years, must lie inside the card's. A row wider than its card takes the price and gives nothing.
func (b *Bundle) checkPlanWindow(spend Spend) error {
	if spend.Plan == nil {
		return nil
	}
	target := b.byID[spend.Plan.Event]
	if target == nil {
		return nil // checkPlanHook reports the broken reference
	}
	slo, shi := ageWindow(spend.When)
	tlo, thi := ageWindow(target.When)
	k := spend.Plan.InYears
	// An open side (0 or MaxAge) of the card bounds nothing: only an age the card names can be missed.
	if tlo > 0 && slo+k < tlo || thi < MaxAge && shi+k > thi {
		return fmt.Errorf("spend %q is open at ages %d–%d, but the card %q it plans in %d year(s) only comes at ages %d–%d: "+
			"narrow the row's age window to %d–%d", spend.ID, slo, shi, target.ID, k, tlo, thi, max(slo, tlo-k), min(shi, thi-k))
	}
	return nil
}
