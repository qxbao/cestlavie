package engine

import (
	"hash/fnv"
	"math/rand/v2"
)

// choiceOrderStream seeds the display order of a card's choices, apart from every other stream.
const choiceOrderStream = 0x9b05688c2b3e6c1f

// displayOrder is the order a card's n choices are shown in (ADR 0035): a permutation drawn from the Life's
// or the Afterlife's seed, the year and the card id, so the same card in the same year always shows the
// same order, and no other draw moves. It reads no RNG state; Decision.Choices keep the declared order.
func displayOrder(seed uint64, year int, cardID string, n int) []int {
	if n < 2 {
		return nil
	}
	h := fnv.New64a()
	h.Write([]byte(cardID))
	rng := rand.New(rand.NewPCG(seed^choiceOrderStream, uint64(year)^h.Sum64()))
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	rng.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })
	return order
}

// Shown is the card's choices in the order the player sees them.
func (d *Decision) Shown() []ChoiceOption {
	if len(d.Order) != len(d.Choices) {
		return d.Choices
	}
	out := make([]ChoiceOption, len(d.Choices))
	for i, k := range d.Order {
		out[i] = d.Choices[k]
	}
	return out
}
