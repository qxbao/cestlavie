package engine

import (
	"slices"
	"strings"

	"cestlavie/server/content"
)

const (
	deathCauseStream = 0x28ada0c07f60e3b1
	maternalStream   = 0x8413d4f6e1bdcb31
)

// DeathLine is the final mortal entry, once the Life has died.
func (l *Life) DeathLine() string { return l.deathLine }

func (l *Life) recordDeath(y Year, cause string) Year {
	l.deathCause = cause
	l.deathLine = strings.ReplaceAll(l.c.Life.DeathText, "{cause}", l.c.Life.DeathCauses[cause])
	y.DeathCause = cause
	y.Entries = append(y.Entries, Entry{EventID: "death", Text: l.deathLine, Heavy: l.c.Safety.DeathHeavy[cause]})
	y.Died = true
	l.status = Dead
	y.Entries = append(y.Entries, l.transferEstate()...)
	l.seal(&y)
	return y
}

func (l *Life) drawDeathCause(mix []float64, scenarios []*content.Scenario) string {
	var weights [len(content.DeathCauseIDs)]float64
	copy(weights[:], mix)
	for _, scenario := range scenarios {
		weights[slices.Index(content.DeathCauseIDs[:], "battle")] += scenario.Mod(content.ModBattleDeaths, 0)
		weights[slices.Index(content.DeathCauseIDs[:], "war")] += scenario.Mod(content.ModWarDeaths, 0)
	}
	boost := func(cause string, factor float64) {
		weights[slices.Index(content.DeathCauseIDs[:], cause)] *= factor
	}
	for _, habit := range l.investment.habits {
		switch habit.ID {
		case "tobacco":
			boost("lung_cancer", 3)
			boost("cardiovascular", 1.2)
		case "alcohol":
			boost("liver_disease", 3)
			boost("road_accident", 1.3)
		case "opium":
			boost("overdose", 4)
		}
	}
	if job := l.work.job; job != nil {
		switch job.ID {
		case "army_service":
			boost("battle", 4)
		case "bus_driver":
			boost("road_accident", 2.5)
		case "miner", "illegal_miner":
			boost("other_accident", 3)
			boost("tuberculosis", 1.5)
		}
	}

	var total float64
	for _, weight := range weights {
		total += weight
	}
	r := l.workRand(l.year, deathCauseStream).Float64() * total
	cause := "other"
	for i, weight := range weights {
		if weight <= 0 {
			continue
		}
		cause = content.DeathCauseIDs[i]
		if r < weight {
			break
		}
		r -= weight
	}
	age := l.Age()
	if age == 0 {
		switch cause {
		case "lung_cancer", "cancer", "cardiovascular", "liver_disease", "overdose":
			return "perinatal"
		}
	}
	if age < adultAge {
		// The illnesses of a long adult life do not name a child's death. A child's heart disease and cancer stay:
		// they are real (congenital and rheumatic heart disease) and the cause tables count them (2026-12-02: mapping
		// them away broke the calibrated cause mix of India 1850 and the UK 1900).
		switch cause {
		case "battle":
			return "war"
		case "lung_cancer", "liver_disease":
			return "other"
		case "overdose":
			if age < 14 {
				return "other"
			}
		}
	}
	return cause
}
