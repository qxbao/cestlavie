package engine

import (
	"fmt"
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

// SetFocus changes the Life's Focus from the year after the currently displayed year.
// Any decision at the displayed year stays pending.
func (l *Life) SetFocus(year int, id string) error {
	if l.investment.decision != nil {
		return fmt.Errorf("the investment card is still pending")
	}
	switch id {
	case "balance":
		id = "balanced"
	case "family_and_friends", "family_friends", "family", "relationships":
		id = "family-friends"
	case "self_improvement", "improvement", "learn":
		id = "self-improvement"
	case "hobbies":
		id = "hobby"
	case "work", "balanced", "family-friends", "health", "self-improvement", "hobby":
	default:
		return fmt.Errorf("unknown Focus %q", id)
	}
	if err := l.advanceToWorkYear(year); err != nil {
		return err
	}
	l.focus = id
	return nil
}

func (l *Life) advanceFocus() {
	switch l.focus {
	case "work":
		if l.work.job != nil {
			skill := l.work.job.Skill
			l.skills[skill] = min(100, l.skills[skill]+1)
		}
	case "family-friends":
		l.apply(content.StatRelations, 1)
	case "health":
		l.apply(content.StatHealth, 1)
	case "self-improvement":
		l.skills["scholarship"] = min(100, l.skills["scholarship"]+1)
	case "hobby":
		l.apply(content.StatHappiness, 1)
	}
}
