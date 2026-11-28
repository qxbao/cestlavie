package engine_test

import (
	"slices"
	"testing"

	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

// A defining event reaches every Life it touches: a Soviet Life that is alive through 1941–1944 meets the
// war card of that period (a major card), however many ordinary cards compete for its years.
func TestMajorCardReachesEveryLifeItTouches(t *testing.T) {
	t.Parallel()
	c, err := content.Load(shippedContent(t))
	if err != nil {
		t.Fatal(err)
	}
	alive := 0
	for seed := uint64(1); seed <= 16; seed++ {
		r := probePlay(t, c, seed, engine.Birth{Year: 1921, Territory: "russia"})
		if r.lastYear < 1944 {
			continue
		}
		alive++
		met := false
		for year := 1941; year <= 1944; year++ {
			met = met || slices.Contains(r.ids[year], "hist_ru_siege_token")
		}
		if !met {
			t.Errorf("seed %d lived through 1941–1944 and met no war card", seed)
		}
	}
	if alive == 0 {
		t.Fatal("no Life survived to 1944")
	}
}
