package engine

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"cestlavie/server/content"
)

// FocusAction records a Focus change made while the player is looking at year.
func FocusAction(year int, id string) string {
	return "focus:" + strconv.Itoa(year) + ":" + id
}

func parseFocusAction(action string) (year int, id string, ok bool) {
	rest, ok := strings.CutPrefix(action, "focus:")
	if !ok {
		return 0, "", false
	}
	date, id, ok := strings.Cut(rest, ":")
	if !ok {
		return 0, "", false
	}
	year, err := strconv.Atoi(date)
	return year, id, err == nil
}

// FocusOption is one Focus on offer in the displayed year.
type FocusOption struct {
	ID      string
	Name    string
	Default bool
	Effects []FocusEffect
}

// FocusEffect is the expected direction of a yearly effect: a stat name, "money" or "skill:<id>".
type FocusEffect struct {
	Key       string
	Direction int
}

// normalizeFocusID maps the aliases older clients and logs used to the canonical id.
func normalizeFocusID(id string) string {
	switch id {
	case "balance":
		return "balanced"
	case "family_and_friends", "family_friends", "family", "relationships":
		return "family-friends"
	case "self_improvement", "improvement", "learn":
		return "self-improvement"
	case "hobbies":
		return "hobby"
	}
	return id
}

// SetFocus changes the Life's Focus from the year after the currently displayed year.
// Any decision at the displayed year stays pending. The id must be on offer at that year; the Focus of the
// following years falls back to the band default whenever the chosen one no longer fits the Life's age.
func (l *Life) SetFocus(year int, id string) error { return l.setFocus(year, id, true) }

// setFocus is SetFocus; a replay (strict false) accepts any known id, because a log written before Focus sets
// were age-banded may name one that was never on offer at that age. The Focus then falls back like any other.
func (l *Life) setFocus(year int, id string, strict bool) error {
	if l.investment.decision != nil {
		return fmt.Errorf("the investment card is still pending")
	}
	id = normalizeFocusID(id)
	if !l.c.HasFocusID(id) {
		return fmt.Errorf("unknown Focus %q", id)
	}
	if err := l.advanceToWorkYear(year); err != nil {
		return err
	}
	if strict && l.focusDef(id, year) == nil {
		return fmt.Errorf("Focus %q is not available at age %d", id, year-l.birthYear)
	}
	l.focus = id
	return nil
}

// focusDef returns the definition of id when it is on offer in year, or nil.
func (l *Life) focusDef(id string, year int) *content.Focus {
	age := year - l.birthYear
	var env *content.Env
	for _, f := range l.c.Focuses {
		if f.ID != id || !f.InBand(age) {
			continue
		}
		if f.Conditional() {
			if env == nil {
				l.resolvingFocus = true
				e := l.workEnv(year)
				l.resolvingFocus = false
				env = &e
			}
			if !f.Available(*env, l.work.job != nil) {
				continue
			}
		} else if f.RequiresJob && l.work.job == nil {
			continue
		}
		return f
	}
	return nil
}

// activeFocus is the Focus that shapes year: the chosen one while it is on offer, else the band default.
func (l *Life) activeFocus(year int) *content.Focus {
	if l.focus != "" {
		if f := l.focusDef(l.focus, year); f != nil {
			return f
		}
	}
	return l.c.DefaultFocus(year - l.birthYear)
}

// focusSkill resolves the pseudo Skill "job" to the Skill of the held Occupation ("" without one).
func (l *Life) focusSkill(skill string) string {
	if skill != content.JobSkill {
		return skill
	}
	if l.work.job == nil {
		return ""
	}
	return l.work.job.Skill
}

func (l *Life) advanceFocus() {
	f := l.activeFocus(l.year)
	if f == nil {
		return
	}
	if l.year-l.birthYear >= adultFocusAge {
		if l.focusYears == nil {
			l.focusYears = map[string]int{}
		}
		l.focusYears[f.ID]++
	}
	for _, stat := range slices.Sorted(maps.Keys(f.Stats)) {
		l.apply(stat, f.Stats[stat])
	}
	for _, skill := range slices.Sorted(maps.Keys(f.Skills)) {
		if s := l.focusSkill(skill); s != "" {
			l.skills[s] = max(0, min(100, l.skills[s]+f.Skills[skill]))
		}
	}
	if f.Money != 0 {
		l.changeMoney(f.Money * l.market.medianIncome)
	}
}

// focusView lists what the player can choose in the displayed year, the Focus in force and the context line.
func (l *Life) focusView() (active string, options []FocusOption, status string) {
	if l.status == Dead {
		return "", nil, ""
	}
	year := l.money.Year
	if year == 0 {
		year = l.year
	}
	age := year - l.birthYear
	if l.work.job == nil && !l.work.retired {
		status = l.c.StatusFor(l.workEnv(year))
	}
	cur := l.activeFocus(year)
	if cur != nil {
		active = cur.ID
		if cur.Status != "" && l.work.job == nil && !l.work.retired {
			status = cur.Status
		}
	}
	for _, f := range l.c.Focuses {
		if !f.InBand(age) || l.focusDef(f.ID, year) != f {
			continue
		}
		o := FocusOption{ID: f.ID, Name: f.Name, Default: f.Default}
		for _, stat := range slices.Sorted(maps.Keys(f.Stats)) {
			o.Effects = append(o.Effects, FocusEffect{Key: stat, Direction: f.Stats[stat]})
		}
		for _, skill := range slices.Sorted(maps.Keys(f.Skills)) {
			if s := l.focusSkill(skill); s != "" {
				o.Effects = append(o.Effects, FocusEffect{Key: "skill:" + s, Direction: f.Skills[skill]})
			}
		}
		if f.Money != 0 {
			o.Effects = append(o.Effects, FocusEffect{Key: "money", Direction: signOf(f.Money)})
		}
		options = append(options, o)
	}
	return active, options, status
}

func signOf(x float64) int {
	if x < 0 {
		return -1
	}
	return 1
}
