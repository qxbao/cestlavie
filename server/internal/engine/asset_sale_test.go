package engine_test

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"cestlavie/server/internal/engine"
)

// A held asset can be sold from Spend & invest: it leaves the holdings, the net worth drops only by the content's
// discount on its value (asset_sale.rate), and the log replays to the same holdings and Money.
func TestAssetSaleReturnsCashAndReplays(t *testing.T) {
	t.Parallel()
	c := loadFixture(t)
	rate := c.Investment.AssetSale.Rate
	birth := engine.Birth{Year: 1985, Territory: "usa"}
	for seed := uint64(1); seed <= 40; seed++ {
		l, err := engine.Start(c, seed, birth)
		if err != nil {
			t.Fatal(err)
		}
		var p played
		p.live(t, l, 25)
		if l.Status() == engine.Dead {
			continue
		}
		opts := l.Investments().Options
		i := slices.IndexFunc(opts, func(o engine.SpendOption) bool { return o.Kind == "asset" && o.ID == "bicycle" && o.Affordable })
		if i < 0 {
			continue
		}
		log := slices.Clone(p.log)
		buy := opts[i].ChoiceID
		if _, err := l.Choose(buy); err != nil {
			t.Fatal(err)
		}
		log = append(log, buy)
		held := l.Investments().Assets
		if len(held) == 0 {
			t.Fatal("the bought bicycle is not held")
		}
		value, worth := held[0].Value, l.Money().NetWorth
		opts = l.Investments().Options
		j := slices.IndexFunc(opts, func(o engine.SpendOption) bool { return o.Kind == "sellasset" && o.ID == "bicycle" })
		if j < 0 {
			t.Fatal("a held asset must offer its sale")
		}
		if math.Abs(opts[j].Price-value*rate) > 1e-6 {
			t.Fatalf("sale price %.2f, want %.2f", opts[j].Price, value*rate)
		}
		sell := opts[j].ChoiceID
		if _, err := l.Choose(sell); err != nil {
			t.Fatal(err)
		}
		log = append(log, sell)
		if slices.ContainsFunc(l.Investments().Assets, func(a engine.AssetHolding) bool { return a.ID == "bicycle" }) {
			t.Fatal("the sold bicycle is still held")
		}
		if got, want := l.Money().NetWorth, worth-value*(1-rate); math.Abs(got-want) > 1e-6 {
			t.Fatalf("net worth after the sale %.2f, want %.2f", got, want)
		}
		r, err := engine.Replay(c, seed, birth, log)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(r.Investments().Assets, l.Investments().Assets) || r.Money() != l.Money() {
			t.Fatal("the sale did not replay")
		}
		return
	}
	t.Fatal("no seed could afford a bicycle at 25")
}
