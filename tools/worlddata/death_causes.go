package main

import (
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

//go:embed death_causes.yml
var deathCausesYAML []byte

const srcDeathCauseEstimate = "death_cause_estimate"

type causeShock struct {
	From   int                `yaml:"from"`
	To     int                `yaml:"to"`
	Shares map[string]float64 `yaml:"shares"`
}

type deathCauseAnchors struct {
	Profiles  map[string]map[string]float64 `yaml:"profiles"`
	Timelines map[string]map[int]string     `yaml:"timelines"`
	Shocks    map[string][]causeShock       `yaml:"shocks"`
	Maternal  map[string]map[int]float64    `yaml:"maternal_per_100000_births"`
}

func readDeathCauses() (deathCauseAnchors, error) {
	var a deathCauseAnchors
	d := yaml.NewDecoder(strings.NewReader(string(deathCausesYAML)))
	d.KnownFields(true)
	if err := d.Decode(&a); err != nil {
		return a, fmt.Errorf("death_causes.yml: %w", err)
	}
	return a, nil
}

func causeTotal(values map[string]float64) (float64, error) {
	var total float64
	for id, share := range values {
		if !slices.Contains(content.DeathCauseIDs[:], id) || math.IsNaN(share) || share < 0 || share > 100 {
			return 0, fmt.Errorf("invalid cause percentage %s: %g", id, share)
		}
	}
	for _, id := range content.DeathCauseIDs {
		total += values[id]
	}
	return total, nil
}

func (a deathCauseAnchors) mixesFor(territory string, from, to int) (map[int]shr, error) {
	nation := nationOf(territory)
	timeline := a.Timelines[seriesKey(territory, a.Timelines)]
	starts := slices.Sorted(maps.Keys(timeline))
	if len(starts) == 0 || starts[0] != from || starts[len(starts)-1] > to {
		return nil, fmt.Errorf("death_causes.yml: %s timeline must cover %d–%d", nation, from, to)
	}
	for _, start := range starts {
		name := timeline[start]
		total, err := causeTotal(a.Profiles[name])
		if err != nil || math.Abs(total-100) > 1e-6 {
			return nil, fmt.Errorf("death_causes.yml: profile %q must contain valid percentages that sum to 100", name)
		}
	}
	shocks := slices.Concat(a.Shocks["all"], a.Shocks[nation])
	if territory != nation {
		shocks = append(shocks, a.Shocks[territory]...)
	}
	for _, shock := range shocks {
		total, err := causeTotal(shock.Shares)
		if err != nil || total <= 0 || total >= 100 || shock.From < from || shock.To > to || shock.From > shock.To {
			return nil, fmt.Errorf("death_causes.yml: invalid shock in %s, %d–%d", territory, shock.From, shock.To)
		}
	}

	rows := make(map[int]shr, to-from+1)
	period := 0
	for year := from; year <= to; year++ {
		if period+1 < len(starts) && starts[period+1] == year {
			period++
		}
		extra := make(map[string]float64)
		for _, shock := range shocks {
			if year >= shock.From && year <= shock.To {
				for id, percent := range shock.Shares {
					extra[id] += percent
				}
			}
		}
		total, err := causeTotal(extra)
		if err != nil || total >= 100 {
			return nil, fmt.Errorf("death_causes.yml: invalid combined shocks in %s, %d", territory, year)
		}
		mix := make(map[string]float64, len(content.DeathCauseIDs))
		profile := a.Profiles[timeline[starts[period]]]
		for _, id := range content.DeathCauseIDs {
			mix[id] = (profile[id]*(1-total/100) + extra[id]) / 100
		}
		rows[year] = shr{srcDeathCauseEstimate, true, roundShares(mix)}
	}
	return rows, nil
}

func (a deathCauseAnchors) maternalFor(territory string, from, to int) (curve, error) {
	points := a.Maternal[seriesKey(territory, a.Maternal)]
	if points[from] <= 0 {
		return curve{}, fmt.Errorf("death_causes.yml: %s maternal mortality missing for %d", territory, from)
	}
	for year, rate := range points {
		if year < from || year > to || !(rate > 0 && rate <= 100000) {
			return curve{}, fmt.Errorf("death_causes.yml: invalid maternal mortality for %s, %d: %g", territory, year, rate)
		}
	}
	return newCurve(points), nil
}
