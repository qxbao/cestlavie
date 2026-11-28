//go:build balance

// Loại đầu vào: daily, study, trade, gang, faith, family, civil, military, corrupt, con, monk, spy, trafficker, artist, revolutionary, healer, Afterlife journeys, Territory × period buckets

package main_test

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"cestlavie/server/balance"
	"cestlavie/server/content"
)

func TestPhase9PacingGoal(t *testing.T) {
	bundle, err := content.Load(os.DirFS("../../content"))
	if err != nil {
		t.Fatal(err)
	}
	design, err := os.ReadFile("../../docs/game-design.md")
	if err != nil {
		t.Fatal(err)
	}

	// The era-gated Pursuits use the birth cohorts from the original pacing report.
	cohorts := map[string]balance.BirthCohort{
		"monk":          {Territory: "vietnam_north", From: 1870, To: 1890},
		"spy":           {Territory: "uk", From: 1930, To: 1945},
		"trafficker":    {Territory: "uk", From: 1950, To: 1965},
		"artist":        {Territory: "vietnam_north", From: 1900, To: 1920},
		"revolutionary": {Territory: "vietnam_north", From: 1880, To: 1905},
		"healer":        {Territory: "uk", From: 1920, To: 1930},
	}

	cmd := exec.CommandContext(t.Context(), "go", "run", "./balancesim", "-n", "250", "-seed", "1", "-variety=false", "../content")
	cmd.Dir = ".."
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("balancesim: %v\n%s", err, output)
	}
	pause := phase9PacingNumber(string(output), phase9Pause)
	if !(pause > 0) {
		t.Error("balancesim must state the fixed decision pause in seconds per card")
	}
	reports := make(map[string]string)
	for _, section := range strings.Split(string(output), "== ")[1:] {
		fields := strings.Fields(section)
		if len(fields) > 0 && reports[fields[0]] == "" {
			reports[fields[0]] = section
		}
	}

	t.Run("Pursuits", func(t *testing.T) {
		for _, pursuit := range bundle.Pursuits {
			t.Run(pursuit.ID, func(t *testing.T) {
				cfg := balance.Config{Pursuit: pursuit.ID, Cohort: cohorts[pursuit.ID], Lives: 5_000, Seed: 1}
				report, err := balance.Simulate(bundle, cfg)
				if err != nil {
					t.Fatal(err)
				}
				// Use the full report sample near either boundary, where a small
				// shift in cadence could affect the result.
				if cadence := report.YearsPerRandomCard; math.Abs(cadence-2) < 0.02 || math.Abs(cadence-3) < 0.02 {
					cfg.Lives = 10_000
					report, err = balance.Simulate(bundle, cfg)
					if err != nil {
						t.Fatal(err)
					}
				}
				if report.Started == 0 {
					t.Fatal("no sampled Lives entered the Pursuit")
				}
				if cadence := report.YearsPerRandomCard; !(cadence >= 2 && cadence <= 3) {
					t.Errorf("%.4f years per random decision card, want 2–3", cadence)
				}
				if pause > 0 {
					minutes := (70*15 + 70/report.YearsPerCard*pause) / 60
					if !(minutes >= 15 && minutes <= 22) {
						t.Errorf("70-year Life would take %.2f minutes at 1x, want 15–22", minutes)
					}
				}
				switch pursuit.ID {
				case "daily", "revolutionary":
					if !(report.Axes["lineage"].Mean > 0) {
						t.Error("the sampled Lives still have zero lineage on average")
					}
					if pursuit.ID == "revolutionary" && !(report.Axes["historical_mark"].P90 > 0) &&
						!phase9DocumentsAxis(design, pursuit.ID, "historical mark") {
						t.Error("historical mark at P90 is zero without a documented explanation")
					}
				case "monk":
					if report.Axes["lineage"].Mean == 0 && !phase9DocumentsAxis(design, pursuit.ID, "lineage") {
						t.Error("the Monk's zero lineage has no documented explanation")
					}
				}
				t.Run("balancesim", func(t *testing.T) {
					phase9CheckPacingReport(t, reports[pursuit.ID], pause)
				})
			})
		}
	})

	t.Run("Afterlife_journeys", func(t *testing.T) {
		report, err := balance.AfterlifeSimulate(bundle, balance.AfterlifeConfig{Souls: 6000, Seed: 1})
		if err != nil {
			t.Fatal(err)
		}
		if report.Journeys == 0 {
			t.Fatal("no natural Afterlife journeys were measured")
		}
		if ratio := report.AfterYears / report.LifeYears; !(ratio >= 0.65 && ratio <= 1.35) {
			t.Errorf("Afterlife/Life median years ratio = %.3f, want 0.65–1.35", ratio)
		}
		if ratio := report.AfterCards / report.LifeCards; !(ratio >= 0.65 && ratio <= 1.35) {
			t.Errorf("Afterlife/Life median decision cards ratio = %.3f, want 0.65–1.35", ratio)
		}
	})

	t.Run("Variety", func(t *testing.T) {
		const livesPerBucket = 20
		results, err := balance.MeasureVariety(bundle, livesPerBucket, 1)
		if err != nil {
			t.Fatal(err)
		}
		buckets := make(map[string]balance.Variety)
		for _, result := range results {
			buckets[phase9Bucket(result.Territory, result.From, result.To)] = result
		}
		// Use the six periods specified in the game design, including the future.
		periods := [][2]int{{1850, 1900}, {1900, 1945}, {1945, 1975}, {1975, 2000}, {2000, 2025}, {2025, 2075}}
		for _, territory := range bundle.World.Territories {
			for _, period := range periods {
				name := phase9Bucket(territory.ID, period[0], period[1])
				t.Run(name, func(t *testing.T) {
					result := buckets[name]
					if result.Lives != livesPerBucket {
						t.Fatalf("measured %d Lives, want %d", result.Lives, livesPerBucket)
					}
					if !(result.Shared >= 0 && result.Shared < 0.30) {
						t.Errorf("card overlap %.4f%%, want strictly below 30%%", 100*result.Shared)
					}
				})
			}
		}
	})
}

func phase9Bucket(territory string, from, to int) string {
	return fmt.Sprintf("%s/%d-%d", territory, from, to)
}

func phase9DocumentsAxis(design []byte, pursuit, axis string) bool {
	doc := strings.NewReplacer("\r\n", "\n", "_", " ").Replace(strings.ToLower(string(design)))
	for _, paragraph := range strings.Split(doc, "\n\n") {
		namesPursuit := strings.Contains(paragraph, pursuit) ||
			(pursuit == "monk" && strings.Contains(paragraph, "monastic"))
		if namesPursuit && strings.Contains(paragraph, axis) {
			return true
		}
	}
	return false
}

const phase9Decimal = `([0-9]+(?:\.[0-9]+)?)`

var (
	phase9Pause     = regexp.MustCompile(`(?i)\b` + phase9Decimal + `\s*(?:s|secs?|seconds?)\s*(?:/|per\s+)\s*(?:decision(?:\s+card)?|card)\b|\bpause\s*(?:/|per\s+)\s*(?:decision(?:\s+card)?|card)\s*[:=]?\s*` + phase9Decimal + `\s*(?:s|secs?|seconds?)\b`)
	phase9Years     = regexp.MustCompile(`(?i)\bmedian[^\n0-9]{0,28}\b` + phase9Decimal + `\s*(?:Life\s+)?years?\b|\bmedian[^\n0-9]{0,28}\byears?[^\n0-9]{0,16}` + phase9Decimal)
	phase9Cards     = regexp.MustCompile(`(?i)\b` + phase9Decimal + `\s+(?:decision\s+)?cards\b|\b(?:decision\s+cards?|cards\s*(?:/|per\s+)\s*Life)\s*[:=]?\s*` + phase9Decimal + `\b`)
	phase9Childhood = regexp.MustCompile(`(?i)\bchildhood\s+cards/Life\s+` + phase9Decimal)
	phase9TimeLine  = regexp.MustCompile(`(?i)(?:play\s*time|\b1\s*[x×])`)
	phase9Duration  = regexp.MustCompile(`(?i)\b` + phase9Decimal + `\s*(?:minutes?|mins?|m)(?:\s*` + phase9Decimal + `\s*(?:seconds?|secs?|s))?\b`)
)

func phase9PacingNumber(report string, pattern *regexp.Regexp) float64 {
	for _, match := range pattern.FindStringSubmatch(report) {
		if number, err := strconv.ParseFloat(match, 64); err == nil {
			return number
		}
	}
	return math.NaN()
}

func phase9CheckPacingReport(t *testing.T, report string, pause float64) {
	t.Helper()
	if report == "" {
		t.Fatal("Pursuit absent from the all-Pursuit balancesim report")
	}
	years := phase9PacingNumber(report, phase9Years)
	cards := phase9PacingNumber(phase9Childhood.ReplaceAllString(report, ""), phase9Cards)
	minutes := math.NaN()
	for _, line := range strings.Split(report, "\n") {
		if !phase9TimeLine.MatchString(line) {
			continue
		}
		if match := phase9Duration.FindStringSubmatch(line); match != nil {
			minutes, _ = strconv.ParseFloat(match[1], 64)
			if seconds, err := strconv.ParseFloat(match[2], 64); err == nil {
				minutes += seconds / 60
			}
			break
		}
	}
	if !(years > 0 && cards > 0 && minutes > 0) {
		t.Errorf("report must show median Life years, decision cards per Life and estimated play time; read %.2f years, %.2f cards, %.2f minutes\n%s",
			years, cards, minutes, report)
		return
	}
	// Allow rounding to whole Life years, cards and minutes in the human-readable report.
	if want := (15*years + pause*cards) / 60; math.Abs(minutes-want) > 0.75 {
		t.Errorf("estimated play time %.2f minutes, want about %.2f at 1x (%.2f years, %.2f cards, %.2f s pause)",
			minutes, want, years, cards, pause)
	}
}
