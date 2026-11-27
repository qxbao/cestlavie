package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

const maxNominalIncomeRatio = 2.5

type nominalIncomeAnchor struct {
	Year     int     `yaml:"year"`
	Currency string  `yaml:"currency"`
	Amount   float64 `yaml:"amount"`
	Measure  string  `yaml:"measure"`
	Source   string  `yaml:"source"`
}

func readNominalUnits(path string) (map[string]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var life struct {
		Units map[string]float64 `yaml:"nominal_units_2010"`
	}
	if err := yaml.Unmarshal(data, &life); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return life.Units, nil
}

func (a *economyAnchors) checkNominalIncome(id string, rows map[int]*yearData, economy map[int]economyYear, changes []content.CurrencyChange, units float64) error {
	anchors := a.NominalIncome[id]
	if len(anchors) == 0 {
		switch nationOf(id) {
		case "china", "vietnam", "russia":
			return fmt.Errorf("economy.yml: %s needs nominal income anchors", id)
		}
		return nil
	}
	if !positive(units) {
		return fmt.Errorf("life.yml: %s needs a positive nominal_units_2010", id)
	}
	periods := a.CurrencyTimelines[id]
	covered := make(map[int]bool, len(periods))
	for _, anchor := range anchors {
		row, ok := economy[anchor.Year]
		if !ok || row.currency.ID != anchor.Currency {
			return fmt.Errorf("economy.yml: %s %d anchor currency %q does not match generated currency %q", id, anchor.Year, anchor.Currency, row.currency.ID)
		}
		if !positive(anchor.Amount) || anchor.Source == "" || (anchor.Measure != "per_capita" && anchor.Measure != "median") {
			return fmt.Errorf("economy.yml: %s %d %s needs a positive nominal income, a measure and a source", id, anchor.Year, anchor.Currency)
		}

		year := rows[anchor.Year]
		gdp := renderedValue(year.gdp.v, gdpDecimals)
		gini := renderedValue(year.gini.v, giniDecimals)
		// Match the engine's baseline log-normal income market and 2010 currency base.
		sigma := math.Sqrt2 * math.Erfinv(max(0, min(0.95, gini)))
		median := gdp * math.Exp(-sigma*sigma/2)
		factor := row.price.v / economy[priceBaseYear].price.v * cashUnitsAt(anchor.Year, changes)
		nominal := median * units * factor
		ratio := nominal / anchor.Amount
		if !positive(ratio) || ratio < 1/maxNominalIncomeRatio || ratio > maxNominalIncomeRatio {
			return fmt.Errorf("economy.yml: %s %d %s: nominal median %.6g differs from anchor %.6g (%s) by more than %.2gx",
				id, anchor.Year, anchor.Currency, nominal, anchor.Amount, anchor.Source, maxNominalIncomeRatio)
		}
		for _, period := range slices.Backward(periods) {
			if period.Year <= anchor.Year {
				covered[period.Year] = true
				break
			}
		}
	}
	for _, period := range periods {
		if !covered[period.Year] {
			return fmt.Errorf("economy.yml: %s %s era starting %d needs a nominal income anchor", id, period.ID, period.Year)
		}
	}
	return nil
}

// cashUnitsAt converts a 2010 currency unit to circulating units at year.
func cashUnitsAt(year int, changes []content.CurrencyChange) float64 {
	factor := 1.0
	for _, change := range changes {
		switch {
		case year < change.Year && change.Year <= priceBaseYear:
			factor *= change.Rate
		case priceBaseYear < change.Year && change.Year <= year:
			factor /= change.Rate
		}
	}
	return factor
}

func renderedValue(value float64, decimals int) float64 {
	rounded, _ := strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals, 64), 64)
	return rounded
}
