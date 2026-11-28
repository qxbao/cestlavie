//go:build balance

package main

import (
	"os"
	"testing"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

func TestOccupationOfferMix(t *testing.T) {
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for year, sector := range map[int]string{1880: "agriculture", 2020: "services"} {
		got, err := balance.SampleJobOffers(c, "russia", year, 350)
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
