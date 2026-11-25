package engine

import (
	"cestlavie/server/content"
)

// Deed is something the Life did. Deeds are recorded neutrally (ADR 0002): no good/bad,
// no morality score; the Faith interprets them at Judgment.
type Deed struct {
	Year    int    `json:"year"`
	Age     int    `json:"age"`
	Kind    string `json:"kind"`
	EventID string `json:"event_id"`
}

// Deeds returns a copy of the Deed log.
func (l *Life) Deeds() []Deed { return append([]Deed(nil), l.deeds...) }

// Legacy is what a Life leaves behind: six axes (0–100), no total score, separate from Judgment.
type Legacy struct {
	Wealth         int `json:"wealth"`
	Power          int `json:"power"`
	Longevity      int `json:"longevity"`
	Happiness      int `json:"happiness"`
	Lineage        int `json:"lineage"`
	HistoricalMark int `json:"historical_mark"` // infamy counts exactly like fame
}

const (
	longevityAge   = 80 // the age that scores a full longevity axis
	lineagePerKid  = 20
	legacyAxisMax  = 100
	minYearsForAvg = 1
)

// Legacy returns the Legacy of a Life that has died (nil while it is still being lived).
func (l *Life) Legacy() *Legacy {
	if l.status != Dead {
		return nil
	}
	children := 0
	for _, f := range l.figures {
		if f.Role == content.RoleChild {
			children++
		}
	}
	renown := l.stats.Renown
	if renown < 0 {
		renown = -renown
	}
	return &Legacy{
		Wealth:         l.stats.Wealth,
		Power:          l.stats.Power,
		Longevity:      min(legacyAxisMax, l.Age()*legacyAxisMax/longevityAge),
		Happiness:      l.happySum / max(l.yearsSeen, minYearsForAvg),
		Lineage:        min(legacyAxisMax, children*lineagePerKid),
		HistoricalMark: renown,
	}
}
