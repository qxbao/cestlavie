package engine

import (
	"strings"

	"cestlavie/server/content"
)

// cardSep joins an answer to the card it was given to in the action log: "<choice>@<card>" (ADR 0024). Choice and
// card ids never hold it.
const cardSep = "@"

// LogEntry is the action-log entry for answering the pending decision with choice: the choice joined to the pending
// card's id, so a replay on changed content stops at the first answer whose card is no longer the one drawn. A
// purchase (investment, Afterlife spend) is not an answer to the card and stays as it is.
func (s *Soul) LogEntry(choice string) string {
	if !isAnswer(choice) {
		return choice
	}
	p := s.Pending()
	if p == nil {
		return choice
	}
	return choice + cardSep + p.EventID
}

// cutCard splits a logged answer into its choice and card; an entry from before ADR 0024 has no card.
func cutCard(id string) (choice, card string, annotated bool) {
	return strings.Cut(id, cardSep)
}

// isAnswer reports whether a bare log entry answers a pending decision (and so can carry its card): every entry that
// is not a setting, a Kin record, a dated action, an Advance or a purchase.
func isAnswer(id string) bool {
	if strings.Contains(id, cardSep) || id == AdvanceAction || isInvestmentAction(id) || isWorkAction(id) ||
		strings.HasPrefix(id, afterlifeSpendPrefix) || strings.HasPrefix(id, birthImprintPfx) ||
		strings.HasPrefix(id, birthKinPrefix) || strings.HasPrefix(id, kinPrefix) || IsKinUpdate(id) {
		return false
	}
	if _, ok := parseGentleAction(id); ok {
		return false
	}
	if _, ok := parseBirthGentleAction(id); ok {
		return false
	}
	if _, _, ok := parseFocusAction(id); ok {
		return false
	}
	if _, _, _, ok := parsePursuitAction(id); ok {
		return false
	}
	return true
}

// LogNeedsCards reports whether a log still holds answers saved without their card (before ADR 0024).
func LogNeedsCards(log []string) bool {
	for _, id := range log {
		if isAnswer(id) {
			return true
		}
	}
	return false
}

// AnnotateLog replays a log on the content it was saved on and returns it with every bare answer joined to the card
// it answered (ADR 0024). Run it only while the Soul is on the version it was played on.
func AnnotateLog(c *content.Bundle, seed uint64, b Birth, log []string) ([]string, error) {
	out := make([]string, len(log))
	copy(out, log)
	if _, err := replaySoul(c, seed, b, log, "", 0, nil, 0, out); err != nil {
		return nil, err
	}
	return out, nil
}

// IsAnswer reports whether a choice answers a pending decision (not a setting, a dated action or a purchase).
func IsAnswer(choice string) bool { return choice != "" && isAnswer(choice) }

// IsAfterlifeSpend reports whether a choice is an Afterlife spend, which a replay places inside the last Advance.
func IsAfterlifeSpend(choice string) bool { return strings.HasPrefix(choice, afterlifeSpendPrefix) }
