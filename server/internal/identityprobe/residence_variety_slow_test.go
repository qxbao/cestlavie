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
		// 300 Lives a bucket (150 pairs): the worst bucket sits near 23% against the 30% target, and 1000 a bucket
		// ran past the 10-minute package timeout on the CI runner.
		report, err := balance.MeasureVariety(c, 300, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(report) == 0 {
			t.Fatal("the variety report contains no Territory-period cohorts")
		}
		for _, cohort := range report {
			t.Logf("%s %d–%d shared %.1f%%", cohort.Territory, cohort.From, cohort.To, 100*cohort.Shared)
			if !(cohort.Shared < .30) {
				t.Errorf("%s %d–%d had %.2f%% shared cards, want under 30%%", cohort.Territory, cohort.From, cohort.To, 100*cohort.Shared)
			}
		}
	})
}
