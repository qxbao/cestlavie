package balance

import (
	"strings"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// takeProofOccupation reports whether the policy answered a pending job board.
func takeProofOccupation(l *engine.Life, job string, year int) bool {
	if l.Occupation().ID == job {
		return false
	}
	d := l.Pending()
	board := d != nil && d.EventID == content.JobOfferID
	if board {
		for _, choice := range d.Choices {
			if strings.HasSuffix(choice.ID, ":"+job) {
				_, err := l.Choose(choice.ID)
				return err == nil
			}
		}
	}
	// An application can be unavailable before the historical or age gate opens.
	_, _ = l.ApplyWorkAction(engine.WorkAction(year, "apply", job))
	return board && l.Status() != engine.Deciding
}

// SampleJobOffers counts the offers shown to a seeded cohort reaching working age in year.
func SampleJobOffers(c *content.Bundle, territory string, year, lives int) (map[string]int, error) {
	counts := map[string]int{}
	for i := range lives {
		l, err := engine.Start(c, uint64(i+1), engine.Birth{Year: year - 18, Territory: territory})
		if err != nil {
			return nil, err
		}
	life:
		for l.Year() <= year && l.Status() != engine.Dead {
			for _, y := range l.Advance() {
				if y.Year == year {
					for _, offer := range y.Work.Offers {
						counts[offer.Sector]++
					}
					break life
				}
			}
			if d := l.Pending(); d != nil {
				if _, err := l.Choose(d.Choices[0].ID); err != nil {
					return nil, err
				}
			}
		}
	}
	return counts, nil
}
