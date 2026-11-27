//go:build slow

// Loại đầu vào: seeded Life cohorts in each history brief period

package identityprobe_test

import (
	"testing"

	"cestlavie/server/balance"
)

func TestResidenceHistoryVariety(t *testing.T) {
	c := identityContent(t)
	t.Run("seeded Life cohorts in each history brief period", func(t *testing.T) {
		// Use the same cohort size as the published variety checks for phase 6.
		report, err := balance.MeasureVariety(c, 1000, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(report) == 0 {
			t.Fatal("the variety report contains no Territory-period cohorts")
		}
		for _, cohort := range report {
			if !(cohort.Shared < .30) {
				t.Errorf("%s %d–%d had %.2f%% shared cards, want under 30%%", cohort.Territory, cohort.From, cohort.To, 100*cohort.Shared)
			}
		}
	})
}
