// Loại đầu vào: Qing and Republican China, PRC redenomination, northern Vietnamese chain, southern Vietnamese chain, imperial and Soviet and modern Russia, unaffected currency chains, real-terms Money, sourced anchors in every currency era, in-range build, build above tolerance, build below tolerance

package main_test

import (
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"cestlavie/server/content"
)

var nominalPlaces = []string{
	"china", "vietnam_north", "vietnam_north_central",
	"vietnam_south_central", "vietnam_south", "russia",
}

func TestPeriodCurrencyIncome(t *testing.T) {
	bundle, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		kind, place string
		year        int
		low, high   float64
	}{
		// Broad historical scale checks from the evidence, independent of the configured anchors.
		{"QingAndRepublicanChina", "china", 1898, 5, 150},
		{"QingAndRepublicanChina", "china", 1934, 8, 250},
		{"QingAndRepublicanChina", "china", 1948, 8, 800},
		{"PRCRedenomination", "china", 1952, 350000, 3000000},
		{"PRCRedenomination", "china", 1955, 30, 350},
		{"PRCRedenomination", "china", 1978, 75, 750},
		{"PRCRedenomination", "china", 1990, 300, 4000},
		{"NorthernVietnameseChain", "vietnam_north", 1930, 5, 350},
		{"NorthernVietnameseChain", "vietnam_north_central", 1930, 5, 350},
		{"SouthernVietnameseChain", "vietnam_south", 1930, 5, 350},
		{"SouthernVietnameseChain", "vietnam_south_central", 1930, 5, 350},
		{"SouthernVietnameseChain", "vietnam_south", 1960, 1500, 25000},
		{"SouthernVietnameseChain", "vietnam_south_central", 1960, 1500, 25000},
		{"ImperialSovietAndModernRussia", "russia", 1913, 40, 700},
		{"ImperialSovietAndModernRussia", "russia", 1938, 300, 7000},
		{"ImperialSovietAndModernRussia", "russia", 1955, 1200, 16000},
		{"ImperialSovietAndModernRussia", "russia", 1980, 300, 4500},
		{"ImperialSovietAndModernRussia", "russia", 2010, 30000, 1000000},
	} {
		t.Run(fmt.Sprintf("%s/%s/%d", check.kind, check.place, check.year), func(t *testing.T) {
			row := bundle.World.Territory(check.place).At(check.year)
			got := periodMedian(bundle, check.place, check.year)
			if !(got >= check.low && got <= check.high) {
				t.Errorf("yearly median is %g %s, expected historical scale [%g, %g]", got, row.Currency.ID, check.low, check.high)
			}
		})
	}

	// The fingerprints cover the years they were pinned on; the years after 2075 are extrapolated (ADR 0026).
	const fingerprintTo = 2075
	t.Run("UnaffectedCurrencyChains", func(t *testing.T) {
		// Fingerprint the baseline's public display factors for the three controls.
		var baseline strings.Builder
		for _, id := range []string{"usa", "uk", "india"} {
			t := bundle.World.Territory(id)
			for y := bundle.World.From; y <= fingerprintTo; y++ {
				fmt.Fprintf(&baseline, "%s %d %.12g\n", id, y, t.At(y).NominalIndex*bundle.Life.NominalUnits2010[id])
			}
		}
		checkNominalFingerprint(t, baseline.String(), "fd5cffcf3e3e125b859d96ebe78f6bb933cc284a1d57a395cff5c200e9cd66e3")
	})

	t.Run("RealTermsMoney", func(t *testing.T) {
		var baseline strings.Builder
		for _, territory := range bundle.World.Territories {
			for y := bundle.World.From; y <= fingerprintTo; y++ {
				row := territory.At(y)
				fmt.Fprintf(&baseline, "%s %d %.12g %.12g\n", territory.ID, y, row.GDP, row.Gini)
			}
		}
		checkNominalFingerprint(t, baseline.String(), "8c734b8ee3810bafaab1c557f42cac03cd8104b92b07af702f63ed7ead26e981")
	})

	t.Run("GermanRegionalDemography", func(t *testing.T) {
		east := bundle.World.Territory("germany_east")
		west := bundle.World.Territory("germany_west")
		// Destatis' 2024 population is about 84 million. Allow the different WPP
		// population base while detecting an unscaled or missing regional series.
		total := east.At(2024).Pop + west.At(2024).Pop
		if total < 82e6 || total > 86e6 {
			t.Errorf("combined 2024 German population = %.0f", total)
		}
		// The former East recorded a large drop in births in the early 1990s.
		// The birth allocation must track that independently of the population.
		birthShare := east.At(1992).Births / (east.At(1992).Births + west.At(1992).Births)
		populationShare := east.At(1992).Pop / (east.At(1992).Pop + west.At(1992).Pop)
		if birthShare >= 0.7*populationShare {
			t.Errorf("1992 eastern births share %.3f should be below its population share %.3f", birthShare, populationShare)
		}
	})

	anchors := readIncomeEvidence(t, bundle)
	t.Run("SourcedAnchorsInEveryCurrencyEra", func(t *testing.T) {
		doc := string(readFile(t, "../../docs/data-sources.md"))
		for _, place := range nominalPlaces {
			territory := bundle.World.Territory(place)
			for from := bundle.World.From; from <= bundle.World.To; {
				currency := territory.At(from).Currency.ID
				to := from
				for to < bundle.World.To && territory.At(to+1).Currency.ID == currency {
					to++
				}
				t.Run(place+"/"+currency, func(t *testing.T) {
					covered := false
					for _, anchor := range anchors {
						if anchor.place != place || anchor.year < from || anchor.year > to ||
							!anchor.inCurrency(territory.At(anchor.year).Currency) {
							continue
						}
						covered = true
						if !strings.Contains(doc, anchor.source) {
							t.Errorf("%d: anchor source %q is absent from docs/data-sources.md", anchor.year, anchor.source)
						}
						got := periodMedian(bundle, place, anchor.year)
						if !(got >= anchor.amount/2.5 && got <= anchor.amount*2.5) {
							t.Errorf("%d: yearly median %g %s is outside 2.5x of %g (%s)", anchor.year, got, currency, anchor.amount, anchor.source)
						}
					}
					if !covered {
						t.Errorf("no sourced nominal income anchor for %s in %d-%d", currency, from, to)
					}
				})
				from = to + 1
			}
		}
	})

	t.Run("WorldDataBuild", func(t *testing.T) {
		probeIncomeBuild(t, bundle, anchors)
	})
}

func periodMedian(bundle *content.Bundle, id string, year int) float64 {
	row := bundle.World.Territory(id).At(year)
	// The game's income spread uses sigma = sqrt(2) * erfinv(Gini).
	z := math.Erfinv(row.Gini)
	realMedian := row.GDP * math.Exp(-z*z)
	return realMedian * row.NominalIndex * bundle.Life.NominalUnits2010[id]
}

func checkNominalFingerprint(t *testing.T, snapshot, want string) {
	t.Helper()
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(snapshot))); got != want {
		t.Errorf("baseline fingerprint changed: got %s, want %s", got, want)
	}
}

type incomeEvidence struct {
	place, currency, source string
	year                    int
	amount                  float64
}

func (a incomeEvidence) inCurrency(currency content.Currency) bool {
	return a.currency == currency.ID || a.currency == currency.Unit
}

func readIncomeEvidence(t *testing.T, bundle *content.Bundle) []incomeEvidence {
	t.Helper()
	var config any
	readYAML(t, "economy.yml", &config)
	places, currencies := map[string]bool{}, map[string]bool{}
	for _, id := range nominalPlaces {
		places[id] = true
		for y := bundle.World.From; y <= bundle.World.To; y++ {
			currencies[bundle.World.Territory(id).At(y).Currency.ID] = true
		}
	}
	// Accept records in a list or keyed by Territory, year or currency.
	var anchors []incomeEvidence
	var walk func(any, incomeEvidence)
	walk = func(node any, row incomeEvidence) {
		if mapping, ok := node.(map[string]any); ok {
			var listed []any
			var numbers []float64
			for key, value := range mapping {
				switch key {
				case "territory", "territory_id":
					row.place, _ = value.(string)
				case "territories":
					listed, _ = value.([]any)
				case "currency", "currency_id", "unit":
					row.currency, _ = value.(string)
				case "source", "source_id":
					row.source, _ = value.(string)
				case "year":
					row.year = int(number(value))
				case "amount", "value", "nominal", "income", "nominal_income",
					"median_income", "nominal_median_income", "per_capita_income":
					row.amount = number(value)
				default:
					if n := number(value); n > 0 {
						numbers = append(numbers, n)
					}
				}
			}
			if row.amount == 0 && len(numbers) == 1 {
				row.amount = numbers[0]
			}
			if row.currency != "" && row.source != "" && row.year >= bundle.World.From && row.year <= bundle.World.To && row.amount > 0 {
				if places[row.place] {
					anchors = append(anchors, row)
				}
				for _, place := range listed {
					if id, ok := place.(string); ok && places[id] {
						row.place = id
						anchors = append(anchors, row)
					}
				}
				return
			}
		}
		switch node := node.(type) {
		case []any:
			for _, child := range node {
				walk(child, row)
			}
		case map[string]any:
			for key, child := range node {
				next := row
				if places[key] {
					next.place = key
				}
				if currencies[key] {
					next.currency = key
				}
				if y, err := strconv.Atoi(key); err == nil && y >= bundle.World.From && y <= bundle.World.To {
					next.year = y
				}
				walk(child, next)
			}
		case map[any]any:
			for key, child := range node {
				next := row
				if y, ok := key.(int); ok && y >= bundle.World.From && y <= bundle.World.To {
					next.year = y
				}
				walk(child, next)
			}
		}
	}
	walk(config, incomeEvidence{})
	slices.SortFunc(anchors, func(a, b incomeEvidence) int { return a.year - b.year })
	return anchors
}

func probeIncomeBuild(t *testing.T, bundle *content.Bundle, anchors []incomeEvidence) {
	t.Helper()
	dir := t.TempDir()
	executable := filepath.Join(dir, "worlddata.exe")
	compile := exec.CommandContext(t.Context(), "go", "build", "-o", executable, "./worlddata")
	compile.Dir = ".."
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile worlddata CLI: %v\n%s", err, output)
	}
	cache := filepath.Join(dir, "cache")
	out := filepath.Join(dir, "world")
	for _, path := range []string{cache, out} {
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeIncomeProbeFile(t, filepath.Join(out, "world.yml"), readFile(t, filepath.Join(worldDir, "world.yml")))
	writeIncomeProbeFile(t, filepath.Join(out, "sources.yml"), readFile(t, filepath.Join(worldDir, "sources.yml")))
	writeIncomeProbeFile(t, filepath.Join(dir, "life.yml"), readFile(t, "../../content/life.yml"))
	writeIncomeBuildSources(t, cache, bundle)

	// Perturb one Qing GDP row in the CLI's raw input, leaving prices and
	// every other anchor year's real income untouched.
	year, amount := 1898, 30.0
	china := bundle.World.Territory("china")
	for _, anchor := range anchors {
		currency := china.At(anchor.year).Currency
		if anchor.place == "china" && currency.ID == "cn_tael" && anchor.inCurrency(currency) {
			year, amount = anchor.year, anchor.amount
			break
		}
	}
	upper, lower := amount, amount
	for _, anchor := range anchors {
		if anchor.place == "china" && anchor.year == year && anchor.inCurrency(china.At(year).Currency) {
			upper = min(upper, anchor.amount)
			lower = max(lower, anchor.amount)
		}
	}
	midpoint := math.Sqrt(upper * lower)
	baseline := periodMedian(bundle, "china", year)
	input := filepath.Join(cache, "gm_income.csv")
	income := string(readFile(t, input))
	row := china.At(year)
	line := fmt.Sprintf("chn,%d,%.12g\n", year, row.GDP)
	if !strings.Contains(income, line) {
		t.Fatalf("fixture lacks the China GDP row for %d", year)
	}
	for _, check := range []struct {
		name   string
		target float64
		reject bool
	}{
		{"InRangeBuild", 0, false},
		{"InRangeBuildNearUpperLimit", max(2.49*upper, midpoint), false},
		{"InRangeBuildNearLowerLimit", min(lower/2.49, midpoint), false},
		{"BuildAboveTolerance", 2.51 * upper, true},
		{"BuildBelowTolerance", lower / 2.51, true},
	} {
		t.Run(check.name, func(t *testing.T) {
			data := income
			if check.target > 0 {
				replacement := fmt.Sprintf("chn,%d,%.12g\n", year, row.GDP*check.target/baseline)
				data = strings.Replace(income, line, replacement, 1)
			}
			writeIncomeProbeFile(t, input, []byte(data))
			cmd := exec.CommandContext(t.Context(), executable, "build", "-cache", cache, "-out", out)
			cmd.Dir = ".."
			output, err := cmd.CombinedOutput()
			if check.reject {
				var exit *exec.ExitError
				if !errors.As(err, &exit) {
					t.Fatalf("expected a nonzero exit for a %d nominal income outside 2.5x of its anchor, got %v\n%s", year, err, output)
				}
				return
			}
			if err != nil {
				t.Fatalf("build with in-range income: %v\n%s", err, output)
			}
			var generated territoryTable
			readYAML(t, filepath.Join(out, "china.yml"), &generated)
			if generated.at(year) == nil {
				t.Errorf("build did not emit the China row for %d", year)
			}
		})
	}
}

func writeIncomeBuildSources(t *testing.T, cache string, bundle *content.Bundle) {
	t.Helper()
	// Small offline source files in the published CSV/gzip formats. The
	// GDP and Gini inputs reproduce the committed real-income series.
	var wpp, gdp, gini, population, births strings.Builder
	wpp.WriteString("ISO3_code,Variant,Time,TPopulation1Jan,Births,LEx,Q5,Q1560,SRB\n")
	gdp.WriteString("geo,time,income_per_person_gdppercapita_ppp_inflation_adjusted\n")
	gini.WriteString("geo,time,inequality_index_gini\n")
	population.WriteString("geo,time,population_total\n")
	births.WriteString("geo,time,crude_birth_rate_births_per_1000_population\n")
	west := bundle.World.Territory("germany_west")
	for _, country := range []struct{ id, iso, geo string }{
		{"china", "CHN", "chn"}, {"russia", "RUS", "rus"}, {"vietnam_north", "VNM", "vnm"},
		{"usa", "USA", "usa"}, {"uk", "GBR", "gbr"}, {"india", "IND", "ind"},
		{"france", "FRA", "fra"},
		{"japan", "JPN", "jpn"},
		{"korea_north", "PRK", "prk"}, {"korea_south", "KOR", "kor"},
		{"indonesia", "IDN", "idn"},
		{"norway", "NOR", "nor"},
		{"germany_east", "DEU", "deu"},
	} {
		territory := bundle.World.Territory(country.id)
		sourceRow := func(y int) content.TerritoryYear {
			row := *territory.At(y)
			if country.iso == "DEU" {
				other := west.At(y)
				row.GDP = (row.GDP*row.Pop + other.GDP*other.Pop) / (row.Pop + other.Pop)
				row.Pop += other.Pop
				row.Births += other.Births
			}
			return row
		}
		fmt.Fprintf(&population, "%s,1850,%.12g\n", country.geo, sourceRow(1850).Pop)
		fmt.Fprintf(&births, "%s,1850,35\n", country.geo)
		for y := bundle.World.From; y <= bundle.World.To; y++ {
			row := sourceRow(y)
			fmt.Fprintf(&gdp, "%s,%d,%.12g\n", country.geo, y, row.GDP)
			fmt.Fprintf(&gini, "%s,%d,%.12g\n", country.geo, y, 100*row.Gini)
			if y >= 1950 {
				fmt.Fprintf(&wpp, "%s,Medium,%d,%.12g,%.12g,65,50,140,105\n", country.iso, y, row.Pop/1000, row.Births/1000)
			}
		}
	}
	for name, data := range map[string]string{
		"gm_income.csv": gdp.String(), "gm_gini.csv": gini.String(), "gm_population.csv": population.String(), "gm_birth_rate.csv": births.String(),
	} {
		writeIncomeProbeFile(t, filepath.Join(cache, name), []byte(data))
	}
	var zipped strings.Builder
	gz := gzip.NewWriter(&zipped)
	if _, err := gz.Write([]byte(wpp.String())); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	writeIncomeProbeFile(t, filepath.Join(cache, "wpp2024_medium.csv.gz"), []byte(zipped.String()))
}

func writeIncomeProbeFile(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}
