// Command balancesim runs N Lives per Pursuit and prints the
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

// cycleSouls is how many Souls are played for the Cycle & Souls rates.
const cycleSouls = 1500

// ledgerSouls is how many random Souls are played for the ledger density line.
const ledgerSouls = 300
const defaultVarietySize = 20

// The World Line report draws futureWorldLines World Lines and plays futureSouls Souls (at most futureMaxLives Lives each) towards the End.
const (
	futureWorldLines = 10000
	futureSouls      = 300
	futureMaxLives   = 12
)

const (
	secondsPerLifeYear     = 15 // the 1x clock in the web client
	secondsPerDecisionCard = 5  // fixed pause for the play-time estimate
)

func estimatedPlayMinutes(years, cards float64) float64 {
	return (years*secondsPerLifeYear + cards*secondsPerDecisionCard) / 60
}

// Paths are the six proof paths and the default Pursuit, in report order.
var Paths = []string{"civil", "trade", "military", "gang", "corrupt", "con", "daily"}

type pursuitCohort struct {
	pursuit string
	bright  string
	birth   balance.BirthCohort
}

// The Phase 6f ladders have era and Territory gates. Compare dark paths with bright
// paths on the same births and retain the original proof paths' worldwide cohorts.
var phase6fCohorts = []pursuitCohort{
	{pursuit: "monk", birth: balance.BirthCohort{Territory: "vietnam_north", From: 1870, To: 1890}},
	{pursuit: "spy", bright: "civil", birth: balance.BirthCohort{Territory: "uk", From: 1930, To: 1945}},
	{pursuit: "trafficker", bright: "trade", birth: balance.BirthCohort{Territory: "uk", From: 1950, To: 1965}},
	{pursuit: "artist", birth: balance.BirthCohort{Territory: "vietnam_north", From: 1900, To: 1920}},
	{pursuit: "revolutionary", birth: balance.BirthCohort{Territory: "vietnam_north", From: 1880, To: 1905}},
	{pursuit: "healer", birth: balance.BirthCohort{Territory: "uk", From: 1920, To: 1930}},
}

func main() {
	n := flag.Int("n", 10000, "Lives per path")
	seed := flag.Uint64("seed", 1, "first seed")
	only := flag.String("path", "", "run only this Pursuit")
	afterlife := flag.Int("afterlife", 0, "play this many whole cycles (Life, Judgment, Afterlife) instead of the proof paths and print the Afterlife report")
	variety := flag.Bool("variety", true, "also print the variety measure per bucket (skip with -variety=false)")
	varietyOnly := flag.Bool("variety-only", false, "report only card overlap and brief-card sightings per bucket")
	varietySize := flag.Int("variety-size", defaultVarietySize, "Number of births per Territory and period in the variety report")
	ledger := flag.Int("ledger", 0, "print only the ledger density report over this many random Souls")
	proofOnly := flag.Bool("proof-only", false, "report only the six proof paths (skip the other Pursuits, birth cohorts, cycle, World Line, ledger and variety reports)")
	future := flag.Bool("future", false, "print only the World Line report: scenario draw rates and Souls reaching the End")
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
	if *varietyOnly {
		runVariety(b, *varietySize, *seed)
		return
	}
	if *future {
		fr, err := balance.FutureSimulate(b, futureWorldLines, futureSouls, futureMaxLives, *seed)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		PrintFuture(os.Stdout, b, fr)
		return
	}
	if *ledger > 0 {
		printLedger(b, *ledger, *seed)
		return
	}
	if *afterlife > 0 {
		r, err := balance.AfterlifeSimulate(b, balance.AfterlifeConfig{Souls: *afterlife, Seed: *seed})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		PrintAfterlife(os.Stdout, r)
		return
	}
	reported := map[string]bool{}
	reportPath := func(p string, cohort balance.BirthCohort) {
		r, err := balance.Simulate(b, balance.Config{Pursuit: p, Lives: *n, Seed: *seed, Cohort: cohort})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		Print(os.Stdout, r)
		reported[p] = true
	}
	for _, p := range Paths {
		if *only == "" || *only == p {
			reportPath(p, balance.BirthCohort{})
		}
	}
	if *proofOnly {
		return
	}
	for _, p := range phase6fCohorts {
		if *only == "" || *only == p.pursuit {
			reportPath(p.pursuit, p.birth)
			if *only == "" && p.bright != "" {
				reportPath(p.bright, p.birth)
			}
		}
	}
	for _, p := range b.Pursuits {
		if !reported[p.ID] && (*only == "" || *only == p.ID) {
			reportPath(p.ID, balance.BirthCohort{})
		}
	}
	if *only == "" {
		cr, err := balance.CycleSimulate(b, cycleSouls, *seed)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		PrintCycle(os.Stdout, cr)
	}
	if *only == "" {
		fr, err := balance.FutureSimulate(b, futureWorldLines, futureSouls, futureMaxLives, *seed)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		PrintFuture(os.Stdout, b, fr)
	}
	if *only == "" {
		printLedger(b, ledgerSouls, *seed)
	}
	if *variety && *only == "" {
		runVariety(b, *varietySize, *seed)
	}
}

func runVariety(b *content.Bundle, lives int, seed uint64) {
	vs, err := balance.MeasureVariety(b, lives, seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	PrintVariety(os.Stdout, vs)
}

// PrintCycle writes how often the cross-Soul events of an account with a second Soul happen (both are meant to be rare).
func PrintCycle(w io.Writer, r balance.CycleReport) {
	fmt.Fprintf(w, "== cycle & souls (%d Souls, each with one other Soul on the account)\n", r.Souls)
	fmt.Fprintf(w, "rebirth into one's own lineage offered at %5.1f%% of chosen Gates (%d of %d; %d Souls had descendants of their own)\n", 100*r.LineageRate(), r.LineageOffered, r.Gates, r.Heirs)
	fmt.Fprintf(w, "familiar-Soul Anomaly met in %5.1f%% of Lives (%d of %d)\n", 100*r.FamiliarRate(), r.Familiar, r.Lives)
}

// PrintVariety writes the variety measure per Territory × period (target: under 30% shared).
func PrintVariety(w io.Writer, vs []balance.Variety) {
	fmt.Fprintf(w, "== variety: share of distinct decision and automatic cards two random Lives of a bucket have in common (target < 30%%)\n")
	fmt.Fprintln(w, "Each Life is followed until death or the End of the Three Worlds.")
	fmt.Fprintln(w, "Lives sample Pursuit preferences and decision answers.")
	for _, v := range vs {
		fmt.Fprintf(w, "%-24s %d–%d  %5.1f%%  (%d Lives, %d brief-card sightings within the birth bucket)\n",
			v.Territory, v.From, v.To, 100*v.Shared, v.Lives, v.BriefSightings)
	}
}

// PrintAfterlife writes the Afterlife report: where Judgment sends the Souls, how far each Role ladder is
// climbed, whether every Realm is reached, and how long an Afterlife journey is next to a Life.
func PrintAfterlife(w io.Writer, r balance.AfterlifeReport) {
	fmt.Fprintf(w, "== afterlife (%d Souls, %d dissolved)\n", r.Souls, r.Dissolved)
	fmt.Fprintf(w, "Life:      median %.0f years, %.0f decision cards\n", r.LifeYears, r.LifeCards)
	fmt.Fprintf(w, "Afterlife: median %.0f years, %.0f drawn decision cards (+%.0f quest steps, not counted) (%d natural journeys)\n", r.AfterYears, r.AfterCards, r.AfterQuestSteps, r.Journeys)
	fmt.Fprintf(w, "-- Judgment sent the Souls to:\n")
	for _, k := range sortedKeys(r.Judged) {
		fmt.Fprintf(w, "  %-18s %d\n", k, r.Judged[k])
	}
	fmt.Fprintf(w, "-- Role ladders (entered / reached the top, median Afterlife year of the top):\n")
	for _, k := range sortedKeys(r.Ladders) {
		l := r.Ladders[k]
		top := 0
		if len(l.TopYears) > 0 {
			top = l.TopYears[len(l.TopYears)/2]
		}
		fmt.Fprintf(w, "  %-20s %5d / %5d  year %d\n", k, l.Entered, l.Top, top)
	}
	if len(r.Standings) > 0 {
		fmt.Fprintf(w, "-- After death, dark against bright Lives (mean share of the Role ladder climbed; Souls of each kind):\n")
		for _, k := range sortedKeys(r.Standings) {
			s := r.Standings[k]
			fmt.Fprintf(w, "  %-14s dark %.2f (%d)  bright %.2f (%d)  ratio %.2f\n", k, s.Dark, s.DarkN, s.Bright, s.BrightN, s.Ratio())
		}
	}
	fmt.Fprintf(w, "-- Realms sought (tried / reached):\n")
	for _, k := range sortedKeys(r.Targets) {
		t := r.Targets[k]
		fmt.Fprintf(w, "  %-18s %5d / %5d\n", k, t.Tried, t.Reached)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Print writes one report: per-axis median / mean / P10–P90 plus cadence and arrest figures.
func Print(w io.Writer, r balance.Report) {
	fmt.Fprintf(w, "== %s (%d Lives)\n", r.Pursuit, r.Lives)
	if r.Cohort != (balance.BirthCohort{}) {
		fmt.Fprintf(w, "births in %s, %d–%d (%d entered)\n", r.Cohort.Territory, r.Cohort.From, r.Cohort.To, r.Started)
	}
	fmt.Fprintf(w, "%-16s %7s %7s %7s %7s %7s\n", "axis", "median", "mean", "p10", "p90", "spread")
	for _, a := range balance.AxisNames {
		d := r.Axes[a]
		fmt.Fprintf(w, "%-16s %7.1f %7.1f %7.1f %7.1f %7.1f\n", a, d.Median, d.Mean, d.P10, d.P90, d.Spread())
	}
	for _, sex := range sortedKeys(r.BySex) {
		d := r.BySex[sex]
		fmt.Fprintf(w, "  %-8s %d entered, composite median %.1f, P10-P90 %.1f-%.1f\n",
			sex, d.Started, d.Composite.Median, d.Composite.P10, d.Composite.P90)
	}
	fmt.Fprintf(w, "years/card %.2f  childhood cards/Life %.2f  never caught %.0f%%\n",
		r.YearsPerCard, r.ChildhoodCards, 100*r.NeverCaught)
	fmt.Fprintf(w, "median Life %.1f years, %.1f decision cards, estimated 1x play time %.1f min (%d s/year + %d s/card)\n",
		r.MedianLifeYears, r.MedianDecisionCards, estimatedPlayMinutes(r.MedianLifeYears, r.MedianDecisionCards),
		secondsPerLifeYear, secondsPerDecisionCard)
	keys := make([]string, 0, len(r.Continuations))
	for k := range r.Continuations {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(w, "  %-28s %d\n", k, r.Continuations[k])
	}
}

// PrintFuture writes the World Line report: how often each scenario is drawn (next to its probability) and how
// many Souls reach the End of the Three Worlds.
func PrintFuture(w io.Writer, b *content.Bundle, r balance.FutureReport) {
	fmt.Fprintf(w, "== future & world line (%d World Lines drawn)\n", r.WorldLines)
	for _, s := range b.Scenarios {
		fmt.Fprintf(w, "%-24s drawn %5.1f%% (probability %4.1f%%)  %d–%d\n", s.ID, 100*r.DrawRate(s.ID), 100*s.Probability, s.Years[0], s.Years[1])
	}
	fmt.Fprintf(w, "Souls reaching the End of the Three Worlds: %5.1f%% (%d of %d Souls, at most %d Lives each; %d of them in an Afterlife, %d Lives played)\n",
		100*r.EndRate(), r.ReachedEnd, r.Souls, r.MaxLives, r.EndByAfter, r.Lives)
	fmt.Fprintln(w, "-- Anomalies along the simulated World Lines (one other Soul on each account at Judgment):")
	printAnomalyRate(w, "Life", r.LifeAnomalies)
	printAnomalyRate(w, "Afterlife", r.AfterlifeAnomalies)
}

func printAnomalyRate(w io.Writer, stage string, r balance.AnomalyRate) {
	fmt.Fprintf(w, "  %s: %.3f Anomalies per %s (%d encounters, %d of %d with at least one)\n",
		stage, r.PerStage(), stage, r.Encounters, r.WithAnomaly, r.Stages)
}

func printLedger(b *content.Bundle, souls int, seed uint64) {
	lr, err := balance.LedgerSimulate(b, souls, seed)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	PrintLedger(os.Stdout, lr)
}

// PrintLedger writes the ledger density: lines per year of a Life and of the first Afterlife years, by stream
// (target of the Moments stream: at least 3 lines per Life year).
func PrintLedger(w io.Writer, r balance.LedgerReport) {
	fmt.Fprintf(w, "== ledger (%d random Souls): lines per year\n", r.Souls)
	fmt.Fprintf(w, "Life:      %.2f lines/year over %d years (target >= 3)\n", r.LifePerYear(), r.LifeYears)
	for _, k := range sortedKeys(r.LifeByKind) {
		fmt.Fprintf(w, "  %-8s %.2f/year\n", kindName(k), float64(r.LifeByKind[k])/float64(max(1, r.LifeYears)))
	}
	fmt.Fprint(w, "  by decade of age:")
	for d, n := range r.DecadeYears {
		if n >= 50 {
			fmt.Fprintf(w, " %d0s %.1f", d, float64(r.DecadeLines[d])/float64(n))
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Afterlife: %.2f lines/year over %d years\n", r.AfterPerYear(), r.AfterYears)
	fmt.Fprint(w, "  Moments per year by Realm (years >= 100):")
	for _, k := range sortedKeys(r.RealmYears) {
		if n := r.RealmYears[k]; n >= 100 {
			fmt.Fprintf(w, " %s %.1f", k, float64(r.RealmMoments[k])/float64(n))
		}
	}
	fmt.Fprintln(w)
	for _, k := range sortedKeys(r.AfterByKind) {
		fmt.Fprintf(w, "  %-8s %.2f/year\n", kindName(k), float64(r.AfterByKind[k])/float64(max(1, r.AfterYears)))
	}
}

func kindName(k string) string {
	if k == "" {
		return "card"
	}
	return k
}
