package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

//go:embed economy.yml
var economyYAML []byte

const (
	priceBaseYear       = 2010
	lastHistoricalYear  = 2025
	srcEconomicEstimate = "economic_estimate"
	srcBLS              = "bls_cpi_u"
)

type currencyLabel struct {
	Unit         string `yaml:"unit"`
	Symbol       string `yaml:"symbol"`
	ModernSymbol string `yaml:"modern_symbol"`
	SymbolSince  int    `yaml:"symbol_since"`
}

type currencyPeriod struct {
	Year          int                           `yaml:"year"`
	ID            string                        `yaml:"id"`
	Source        string                        `yaml:"source"`
	Estimated     bool                          `yaml:"estimated"`
	Rate          float64                       `yaml:"rate"`
	RateEstimated bool                          `yaml:"rate_estimated"`
	HoldingRates  []content.CurrencyHoldingRate `yaml:"holding_rates"`
}

type economyAnchors struct {
	Currencies          map[string]currencyLabel         `yaml:"currencies"`
	CurrencyTimelines   map[string][]currencyPeriod      `yaml:"currency_timelines"`
	PriceEstimates      map[string]map[int]float64       `yaml:"price_estimates"`
	NominalIncome       map[string][]nominalIncomeAnchor `yaml:"nominal_income_anchors"`
	USPriceObservations map[int]float64                  `yaml:"us_price_observations"`
	EmploymentEstimates map[string]map[int][3]float64    `yaml:"employment_estimates"`
}

type economyYear struct {
	currency content.Currency
	price    val
	sectors  map[string]float64
}

func (a *economyAnchors) economyFor(id string, from, to int) (map[int]economyYear, []content.CurrencyChange, error) {
	employment := seriesKey(id, a.EmploymentEstimates)
	prices, observed, err := a.priceCurve(id, from, to)
	if err != nil {
		return nil, nil, err
	}
	sectors, err := a.sectorCurves(employment, from, to)
	if err != nil {
		return nil, nil, err
	}
	periods := a.CurrencyTimelines[id]
	if len(periods) == 0 || periods[0].Year != from {
		return nil, nil, fmt.Errorf("economy.yml: %s currency timeline must start in %d", id, from)
	}
	changes := make([]content.CurrencyChange, 0, len(periods)-1)
	for i, p := range periods {
		label := a.Currencies[p.ID]
		if p.Source == "" || label.Unit == "" || label.Symbol == "" {
			return nil, nil, fmt.Errorf("economy.yml: %s %d has no sourced currency label for %q", id, p.Year, p.ID)
		}
		if i == 0 {
			continue
		}
		prev := periods[i-1]
		if p.Year <= prev.Year || p.Year > to || p.ID == prev.ID || !positive(p.Rate) {
			return nil, nil, fmt.Errorf("economy.yml: %s %d has an invalid currency transition", id, p.Year)
		}
		changes = append(changes, content.CurrencyChange{
			Year: p.Year, From: prev.ID, To: p.ID, Rate: p.Rate, HoldingRates: p.HoldingRates,
			Src: p.Source, Est: p.RateEstimated,
		})
	}

	periodIndex := 0
	rows := make(map[int]economyYear, to-from+1)
	for y := from; y <= to; y++ {
		if periodIndex+1 < len(periods) && y == periods[periodIndex+1].Year {
			periodIndex++
		}
		p := periods[periodIndex]
		label := a.Currencies[p.ID]
		symbol := label.Symbol
		if label.SymbolSince != 0 && y >= label.SymbolSince {
			symbol = label.ModernSymbol
		}
		price := val{prices.atOnTrend(y), srcEconomicEstimate, true}
		if _, ok := observed[y]; ok {
			price.src, price.est = srcBLS, false
		}
		shares := make(map[string]float64, len(sectors))
		for i, c := range sectors {
			shares[content.SectorIDs[i]] = c.at(y, false)
		}
		rows[y] = economyYear{
			currency: content.Currency{ID: p.ID, Unit: label.Unit, Symbol: symbol, Src: p.Source, Est: p.Estimated || y > lastHistoricalYear},
			price:    price,
			sectors:  roundShares(shares),
		}
	}
	return rows, changes, nil
}

func (a *economyAnchors) priceCurve(territory string, from, to int) (curve, map[int]float64, error) {
	key := territory
	estimates, ok := a.PriceEstimates[key]
	if !ok {
		key = nationOf(territory)
		estimates = a.PriceEstimates[key]
	}
	if horizon := min(to, anchorHorizon); !positive(estimates[from]) || !positive(estimates[horizon]) {
		return curve{}, nil, fmt.Errorf("economy.yml: %s price estimates must cover %d-%d", key, from, horizon)
	}
	points := make(map[int]float64, len(estimates))
	for y, v := range estimates {
		points[y] = v
	}
	var observed map[int]float64
	if territory == "usa" {
		observed = a.USPriceObservations
		base := observed[priceBaseYear]
		if !positive(base) {
			return curve{}, nil, fmt.Errorf("economy.yml: US CPI has no valid %d baseline", priceBaseYear)
		}
		for y, v := range observed {
			points[y] = 100 * (v / base)
		}
	}
	if points[priceBaseYear] != 100 {
		return curve{}, nil, fmt.Errorf("economy.yml: %s price index must be 100 in %d", key, priceBaseYear)
	}
	for y, v := range points {
		if !positive(v) {
			return curve{}, nil, fmt.Errorf("economy.yml: %s has an invalid price level in %d", key, y)
		}
	}
	return newCurve(points), observed, nil
}

func (a *economyAnchors) sectorCurves(nation string, from, to int) ([3]curve, error) {
	var out [3]curve
	anchors := a.EmploymentEstimates[nation]
	_, first := anchors[from]
	_, last := anchors[min(to, anchorHorizon)]
	if !first || !last {
		return out, fmt.Errorf("economy.yml: %s employment estimates must cover %d–%d", nation, from, min(to, anchorHorizon))
	}
	var points [3]map[int]float64
	for i := range points {
		points[i] = make(map[int]float64, len(anchors))
	}
	for y, shares := range anchors {
		var sum float64
		for i, v := range shares {
			if math.IsNaN(v) || v < 0 || v > 1 {
				return out, fmt.Errorf("economy.yml: %s has an invalid employment share in %d", nation, y)
			}
			points[i][y] = v
			sum += v
		}
		if math.Abs(sum-1) > 1e-6 {
			return out, fmt.Errorf("economy.yml: %s employment shares do not sum to 1 in %d", nation, y)
		}
	}
	for i := range out {
		out[i] = newCurve(points[i])
	}
	return out, nil
}

func positive(v float64) bool { return v > 0 && !math.IsInf(v, 0) }

func readEconomy() (economyAnchors, error) {
	var a economyAnchors
	d := yaml.NewDecoder(strings.NewReader(string(economyYAML)))
	d.KnownFields(true)
	if err := d.Decode(&a); err != nil {
		return economyAnchors{}, fmt.Errorf("economy.yml: %w", err)
	}
	return a, nil
}

func renderCurrencyChanges(b *strings.Builder, changes []content.CurrencyChange) {
	if len(changes) == 0 {
		b.WriteString("currency_changes: []\n")
		return
	}
	b.WriteString("currency_changes:\n")
	for _, c := range changes {
		fmt.Fprintf(b, "  - {year: %d, from: %q, to: %q, rate: %g, s: %q, e: %t", c.Year, c.From, c.To, c.Rate, c.Src, c.Est)
		if len(c.HoldingRates) > 0 {
			b.WriteString(", holding_rates: [")
			for i, holding := range c.HoldingRates {
				if i > 0 {
					b.WriteString(", ")
				}
				fmt.Fprintf(b, "{holding: %q, bands: [", holding.Holding)
				for j, band := range holding.Bands {
					if j > 0 {
						b.WriteString(", ")
					}
					b.WriteString("{")
					if band.UpTo != nil {
						fmt.Fprintf(b, "up_to: %g, ", *band.UpTo)
					}
					fmt.Fprintf(b, "rate: %g}", band.Rate)
				}
				b.WriteString("]}")
			}
			b.WriteString("]")
		}
		b.WriteString("}\n")
	}
}

func renderEconomy(b *strings.Builder, row economyYear) {
	c := row.currency
	fmt.Fprintf(b, ", currency: {id: %q, unit: %q, symbol: %q, s: %q, e: %t}", c.ID, c.Unit, c.Symbol, c.Src, c.Est)
	fmt.Fprintf(b, ", price_level: [%g, %s, %t]", row.price.v, row.price.src, row.price.est)
	fmt.Fprintf(b, ", sectors: {s: %s, e: true, v: {agriculture: %g, industry: %g, services: %g}}",
		srcEconomicEstimate, row.sectors["agriculture"], row.sectors["industry"], row.sectors["services"])
}
