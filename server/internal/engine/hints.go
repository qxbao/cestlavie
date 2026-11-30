package engine

import (
	"math"
	"sort"

	"cestlavie/server/content"
)

// ChoiceEffect is an effect hint on an option: the expected direction of a stat (or of "money") as a
// sign and a strength (±1 mild, ±2 strong). Exact numbers are never exposed.
type ChoiceEffect struct {
	Key       string `json:"key"`
	Direction int    `json:"direction"`
	// Delta is the exact change in stat points when the effect is certain (a spend, a setting), else 0.
	Delta int `json:"delta,omitempty"`
}

// Hint rule. For each stat the hint is the probability-weighted expected change over the option's
// outcome table (weights from Outcome.Adjusted, like riskOf), so it is a pure function of the content
// and the current Env: no RNG, no state change. Follow-up events (`then`) are not looked through.
//
//	stats (points):                 |E| >= 2 -> ±1, |E| >= 6 -> ±2
//	money (years of median income): |E| >= 0.05 -> ±1, |E| >= 0.5 -> ±2
//
// At most maxHints are kept, strongest first (|E| relative to the mild threshold, ties by key). On a card, a bad
// outcome of odds hintWorstShare or more that takes a strong amount (stats −6, money −0.5) marks that key as a
// strong fall whatever the average says, so the stake is seen before the choice (one more hint may then show).
const (
	maxHints        = 3
	hintStatMild    = 2.0
	hintStatStrong  = 6.0
	hintMoneyMild   = 0.05
	hintMoneyStrong = 0.5
	hintMoneyKey    = "money"
	// hintWorstShare is the odds from which a bad outcome's heavy loss shows as a strong fall (see outcomeHints).
	hintWorstShare = 0.15
)

type hintAcc map[string]float64

func (h hintAcc) add(effects content.Effects, w float64) {
	for k, d := range effects.Stats {
		h[k] += w * float64(d)
	}
	if effects.Money != 0 {
		h[hintMoneyKey] += w * effects.Money
	}
}

func (h hintAcc) hints() []ChoiceEffect {
	type scored struct {
		e     ChoiceEffect
		score float64
	}
	var all []scored
	for k, v := range h {
		mild, strong := hintStatMild, hintStatStrong
		if k == hintMoneyKey {
			mild, strong = hintMoneyMild, hintMoneyStrong
		}
		a := math.Abs(v)
		if a < mild {
			continue
		}
		dir := 1
		if a >= strong {
			dir = 2
		}
		if v < 0 {
			dir = -dir
		}
		all = append(all, scored{ChoiceEffect{Key: k, Direction: dir}, a / mild})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].e.Key < all[j].e.Key
	})
	var out []ChoiceEffect
	for _, s := range all[:min(maxHints, len(all))] {
		out = append(out, s.e)
	}
	return out
}

// outcomeHints is the effect hints of a weighted outcome table.
func outcomeHints(env content.Env, outs []content.Outcome) []ChoiceEffect {
	weights := make([]float64, len(outs))
	var total float64
	for i := range outs {
		weights[i], _ = outs[i].Adjusted(env)
		total += weights[i]
	}
	if total <= 0 {
		return nil
	}
	acc := hintAcc{}
	for i := range outs {
		acc.add(outs[i].EffectsFor(env.Faith), weights[i]/total)
	}
	hints := acc.hints()
	// A heavy loss a bad outcome brings at fair odds shows as a strong fall even when the average hides it
	// (2026-12-01 playtest: "Xung phong lên tuyến đầu" read health −1 while one time in three it cost 14 Health).
	for i := range outs {
		if !outs[i].Bad || weights[i]/total < hintWorstShare {
			continue
		}
		e := outs[i].EffectsFor(env.Faith)
		for _, k := range sortedKeys(e.Stats) { // in key order: a map's order would change the hints on replay
			if float64(e.Stats[k]) <= -hintStatStrong {
				hints = markWorst(hints, k)
			}
		}
		if e.Money <= -hintMoneyStrong {
			hints = markWorst(hints, hintMoneyKey)
		}
	}
	if len(hints) > maxHints+1 {
		hints = hints[:maxHints+1]
	}
	return hints
}

// markWorst sets the hint of key to a strong fall, adding it when the average left it out.
func markWorst(hints []ChoiceEffect, key string) []ChoiceEffect {
	for i := range hints {
		if hints[i].Key == key {
			hints[i].Direction = min(hints[i].Direction, -2)
			return hints
		}
	}
	return append([]ChoiceEffect{{Key: key, Direction: -2}}, hints...)
}

// effectsHints is the effect hints of a certain effect (an asset, a spend or a quest choice).
func effectsHints(effects content.Effects) []ChoiceEffect {
	acc := hintAcc{}
	acc.add(effects, 1)
	return acc.hints()
}
