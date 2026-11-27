package content

import (
	"fmt"
	"math"
	"strings"
)

// SectorIDs gives the order of the agriculture, industry and services shares.
var SectorIDs = [...]string{"agriculture", "industry", "services"}

// Currency names the circulating unit that the game uses in a Territory-year.
type Currency struct {
	ID, Unit, Symbol string
	Src              string
	Est              bool
}

// CurrencyChange is a switch of the circulating unit. Rate is the cash rate in
// old units (From) per one new unit (To). HoldingRates lists exceptions by holding.
type CurrencyChange struct {
	Year         int
	From, To     string
	Rate         float64
	HoldingRates []CurrencyHoldingRate
	Src          string
	Est          bool
}

// CurrencyHoldingRate gives the ordered marginal bands for one type of holding.
type CurrencyHoldingRate struct {
	Holding string             `yaml:"holding"`
	Bands   []CurrencyRateBand `yaml:"bands"`
}

// CurrencyRateBand applies to the portion above the previous band's limit (or
// zero) through UpTo, measured in old units. A nil limit covers the remainder.
type CurrencyRateBand struct {
	UpTo *float64 `yaml:"up_to" json:"up_to,omitempty"`
	Rate float64  `yaml:"rate" json:"rate"`
}

// EmploymentShares is the sourced split of employment by sector.
type EmploymentShares struct {
	Agriculture, Industry, Services float64
	Src                             string
	Est                             bool
}

// Use pointers for the estimate flags so the loader can distinguish false from
// a missing flag.
type economicSource struct {
	Src string `yaml:"s"`
	Est *bool  `yaml:"e"`
}

func (s economicSource) check(where string, sources map[string]Source, bad func(error)) bool {
	if _, ok := sources[s.Src]; !ok {
		bad(fmt.Errorf("%s has unknown source %q", where, s.Src))
	}
	return s.checkEstimated(where, bad)
}

func (s economicSource) checkEstimated(where string, bad func(error)) bool {
	if s.Est == nil {
		bad(fmt.Errorf("%s needs an explicit estimated flag", where))
		return false
	}
	return *s.Est
}

type currencyRow struct {
	ID             string         `yaml:"id"`
	Unit           string         `yaml:"unit"`
	Symbol         string         `yaml:"symbol"`
	EconomicSource economicSource `yaml:",inline"`
}

type employmentRow struct {
	EconomicSource economicSource     `yaml:",inline"`
	V              map[string]float64 `yaml:"v"`
}

type currencyChangeRow struct {
	Year           int                   `yaml:"year"`
	From           string                `yaml:"from"`
	To             string                `yaml:"to"`
	Rate           float64               `yaml:"rate"`
	HoldingRates   []CurrencyHoldingRate `yaml:"holding_rates"`
	EconomicSource economicSource        `yaml:",inline"`
}

func loadCurrency(raw currencyRow, where string, sources map[string]Source, bad func(error)) Currency {
	if strings.TrimSpace(raw.ID) == "" || strings.TrimSpace(raw.Unit) == "" || strings.TrimSpace(raw.Symbol) == "" {
		bad(fmt.Errorf("%s: currency needs id, unit and symbol", where))
	}
	est := raw.EconomicSource.check(where+": currency", sources, bad)
	return Currency{ID: raw.ID, Unit: raw.Unit, Symbol: raw.Symbol, Src: raw.EconomicSource.Src, Est: est}
}

func loadEmployment(raw employmentRow, where string, sources map[string]Source, bad func(error)) EmploymentShares {
	est := raw.EconomicSource.checkEstimated(where+": sectors", bad)
	if len(raw.V) != len(SectorIDs) {
		bad(fmt.Errorf("%s: sectors must specify agriculture, industry and services", where))
	}
	values, _ := shares(where, "sectors", Shares{Src: raw.EconomicSource.Src, Est: est, V: raw.V}, SectorIDs[:], sources, bad)
	return EmploymentShares{Agriculture: values[0], Industry: values[1], Services: values[2], Src: raw.EconomicSource.Src, Est: est}
}

func loadCurrencyChanges(t *Territory, df *dataFile, from, to int, sources map[string]Source, bad func(error)) {
	last := from
	byYear := make(map[int]currencyChangeRow, len(df.CurrencyChanges))
	for _, c := range df.CurrencyChanges {
		where := fmt.Sprintf("Territory %q currency change in %d", t.ID, c.Year)
		est := c.EconomicSource.check(where, sources, bad)
		if c.Year <= last || c.Year > to {
			bad(fmt.Errorf("%s must be in ascending order within %d–%d", where, from+1, to))
			continue
		}
		last = c.Year
		if c.From == "" || c.To == "" || c.From == c.To || !positiveFinite(c.Rate) {
			bad(fmt.Errorf("%s needs different currency IDs and a finite positive rate", where))
		}
		checkHoldingRates(c.HoldingRates, where, bad)
		byYear[c.Year] = c
		t.CurrencyChanges = append(t.CurrencyChanges, CurrencyChange{
			Year: c.Year, From: c.From, To: c.To, Rate: c.Rate, HoldingRates: c.HoldingRates,
			Src: c.EconomicSource.Src, Est: est,
		})
	}
	for year := from + 1; year <= to; year++ {
		prev, next := df.Years[year-1].Currency.ID, df.Years[year].Currency.ID
		if prev == "" || next == "" {
			continue // buildYears already reports missing rows or currencies.
		}
		c, found := byYear[year]
		if prev != next && !found {
			bad(fmt.Errorf("Territory %q year %d: missing conversion from %q to %q", t.ID, year, prev, next))
		}
		if found && (prev == next || c.From != prev || c.To != next) {
			bad(fmt.Errorf("Territory %q year %d: conversion does not match consecutive currency rows %q and %q", t.ID, year, prev, next))
		}
	}
}

func checkHoldingRates(rates []CurrencyHoldingRate, where string, bad func(error)) {
	seen := make(map[string]bool, len(rates))
	for _, holding := range rates {
		if strings.TrimSpace(holding.Holding) == "" || holding.Holding == "cash" || seen[holding.Holding] {
			bad(fmt.Errorf("%s has an invalid or duplicate holding %q", where, holding.Holding))
		}
		seen[holding.Holding] = true
		if len(holding.Bands) == 0 || holding.Bands[len(holding.Bands)-1].UpTo != nil {
			bad(fmt.Errorf("%s: %q needs a final unbounded rate band", where, holding.Holding))
		}
		var lower float64
		for i, band := range holding.Bands {
			if !positiveFinite(band.Rate) {
				bad(fmt.Errorf("%s: %q band %d needs a finite positive rate", where, holding.Holding, i+1))
			}
			if i == len(holding.Bands)-1 {
				continue
			}
			if band.UpTo == nil || !positiveFinite(*band.UpTo) || *band.UpTo <= lower {
				bad(fmt.Errorf("%s: %q band %d needs an increasing finite upper limit", where, holding.Holding, i+1))
				continue
			}
			lower = *band.UpTo
		}
	}
}

func (t *Territory) indexNominalCurrency() {
	if len(t.years) == 0 {
		return
	}
	const baseYear = 2010
	basePrice := t.At(baseYear).PriceLevel.V
	if !positiveFinite(basePrice) {
		return // incomplete World data has already been diagnosed by the loader
	}
	rate, anchorRate, next := 1.0, 1.0, 0
	for i := range t.years {
		y := &t.years[i]
		year := t.from + i
		if next < len(t.CurrencyChanges) && t.CurrencyChanges[next].Year == year {
			change := &t.CurrencyChanges[next]
			if positiveFinite(change.Rate) {
				rate /= change.Rate
				y.CurrencyChange = change
			}
			next++
		}
		y.NominalIndex = rate * (y.PriceLevel.V / basePrice)
		if year <= baseYear || i == 0 {
			anchorRate = rate
		}
	}
	for i := range t.years {
		t.years[i].NominalIndex /= anchorRate
	}
}

func positiveFinite(v float64) bool { return v > 0 && !math.IsInf(v, 0) }
