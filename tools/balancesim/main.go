// Command balancesim runs N Lives per proof path with a forced Pursuit and prints the
// per-axis Legacy distributions (design: Life, "balanced by bulk simulation").
//
//	go run ./balancesim -n 10000 ../content
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

// Paths are the six proof paths and the default Pursuit, in report order.
var Paths = []string{"civil", "trade", "military", "gang", "corrupt", "con", "daily"}

func main() {
	n := flag.Int("n", 10000, "Lives per path")
	seed := flag.Uint64("seed", 1, "first seed")
	only := flag.String("path", "", "run only this Pursuit")
	flag.Parse()
	dir := "../content"
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	b, err := content.Load(os.DirFS(dir))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, p := range Paths {
		if *only != "" && *only != p {
			continue
		}
		r, err := balance.Simulate(b, balance.Config{Pursuit: p, Lives: *n, Seed: *seed})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		Print(os.Stdout, r)
	}
}

// Print writes one report: per-axis median / mean / P10–P90 plus cadence and arrest figures.
func Print(w io.Writer, r balance.Report) {
	fmt.Fprintf(w, "== %s (%d Lives)\n", r.Pursuit, r.Lives)
	fmt.Fprintf(w, "%-16s %7s %7s %7s %7s %7s\n", "axis", "median", "mean", "p10", "p90", "spread")
	for _, a := range balance.AxisNames {
		d := r.Axes[a]
		fmt.Fprintf(w, "%-16s %7.1f %7.1f %7.1f %7.1f %7.1f\n", a, d.Median, d.Mean, d.P10, d.P90, d.Spread())
	}
	fmt.Fprintf(w, "years/card %.2f  childhood cards/Life %.2f  never caught %.0f%%\n",
		r.YearsPerCard, r.ChildhoodCards, 100*r.NeverCaught)
	keys := make([]string, 0, len(r.Continuations))
	for k := range r.Continuations {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "  %-28s %d\n", k, r.Continuations[k])
	}
}
