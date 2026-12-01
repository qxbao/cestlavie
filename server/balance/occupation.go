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

// sampleWindow is how many years after the sampled year a first job board still counts.
const sampleWindow = 2

// SampleJobOffers counts the offers of the first job board each Life of a seeded cohort reaching working age in year
// is shown, from that year to sampleWindow years later.
func SampleJobOffers(c *content.Bundle, territory string, year, lives int) (map[string]int, error) {
	counts := map[string]int{}
	for i := range lives {
		l, err := engine.Start(c, uint64(i+1), engine.Birth{Year: year - 18, Territory: territory})
		if err != nil {
			return nil, err
		}
	life:
		// The first board from that year on, within sampleWindow years: at 18 many Lives spend the exact year on a
		// school entrance or a planned card, which come before an unsolicited job board (2026-12-01), and a sample
		// of that one year alone fell under the size the mix needs.
		for l.Year() <= year+sampleWindow && l.Status() != engine.Dead {
			for _, y := range l.Advance() {
				if y.Year >= year && len(y.Work.Offers) > 0 {
					for _, offer := range y.Work.Offers {
						counts[offer.Sector]++
					}
					break life
				}
				if y.Year > year+sampleWindow {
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
