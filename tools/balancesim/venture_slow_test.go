//go:build balance

package main

import (
	"os"
	"testing"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

// About 1 in 200 Lives that open a Venture build one valued at a billion constant dollars (ADR 0021): rare enough to
// tell, common enough to chase. The gate holds the rate between 1 in 400 and 1 in 100; retune the Venture numbers in
// content/investment.yml (business_rules.venture, capital_markets), never the gate.
func TestVentureBillionRate(t *testing.T) {
	const n = 20000
	c, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := balance.VentureSimulate(c, n, 1)
	if err != nil {
		t.Fatal(err)
	}
	if r.Opened < 2000 {
		t.Fatalf("only %d of %d sampled founders opened a Venture", r.Opened, n)
	}
	if rate := r.BillionRate(); rate < 1.0/400 || rate > 1.0/100 {
		t.Fatalf("%d of %d Ventures reached a billion (1 in %.0f), want 1 in 100-400", r.Billion, r.Opened, 1/max(rate, 1e-9))
	}
}
