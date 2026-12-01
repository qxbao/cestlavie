//go:build balance

package main

import (
	"os"
	"testing"

	"cestlavie/server/balance"
)

func TestOccupationOfferMix(t *testing.T) {
	c, err := balance.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	// 2019, not 2020: the 2020 pandemic is a defining card, which takes its year before the job board (2026-11-30).
	for year, sector := range map[int]string{1880: "agriculture", 2019: "services"} {
		// 700 Lives: born 1862 in Russia, about half die before 18 and many already work, so 350 Lives no longer
		// gave the 400 offers the mix needs (2026-12-02; the target, a majority of the sector, is unchanged).
		got, err := balance.SampleJobOffers(c, "russia", year, 700)
		if err != nil {
			t.Fatal(err)
		}
		total := got["agriculture"] + got["industry"] + got["services"]
		if total < 400 || got[sector]*2 <= total {
			t.Errorf("%d: want a majority of %s offers, got %v", year, sector, got)
		}
		t.Logf("%d: %v", year, got)
	}
}
