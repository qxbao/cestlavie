package engine

import (
	"slices"

	"cestlavie/server/content"
)

// The Karma Ledger (ADR 0028, content/karma.yml): debts and favours a Soul carries between Lives. An outcome writes
// one; in every later Life, until it is settled or lapses, cards read it as `karma.<kind>`, so the card written for
// it can come due tied to a person of that Life. No draw of its own: replay rebuilds it from the choice log.

// KarmaDebt is one open entry of the ledger: its kind and the number of the Life that made it (1 = the first).
type KarmaDebt struct {
	Kind string `json:"kind"`
	Life int    `json:"life"`
}

// KarmaLine is a ledger entry as the player reads it.
type KarmaLine struct {
	Kind string
	Text string
	Past bool // made in an earlier Life
}

// hookKarma applies an outcome's karma hook: add writes a debt of this Life (one per kind and Life), settle clears
// the oldest open debt of that kind, one made in an earlier Life first.
func (l *Life) hookKarma(h *content.KarmaHook) {
	if h == nil {
		return
	}
	if h.Settle != "" {
		i := slices.IndexFunc(l.karma, func(d KarmaDebt) bool { return d.Kind == h.Settle && d.Life < l.lifeNo })
		if i < 0 {
			i = slices.IndexFunc(l.karma, func(d KarmaDebt) bool { return d.Kind == h.Settle })
		}
		if i >= 0 {
			l.karma = slices.Delete(l.karma, i, i+1)
		}
	}
	if h.Add != "" && !slices.Contains(l.karma, KarmaDebt{Kind: h.Add, Life: l.lifeNo}) {
		l.karma = append(l.karma, KarmaDebt{Kind: h.Add, Life: l.lifeNo})
	}
}

// karmaEnv is `karma` in `when`: the open debts made in earlier Lives, by kind.
func (l *Life) karmaEnv() map[string]bool {
	env := map[string]bool{}
	for _, d := range l.karma {
		if d.Life < l.lifeNo {
			env[d.Kind] = true
		}
	}
	return env
}

// Karma returns the open entries of the ledger, those carried in and those made in this Life, oldest first.
func (l *Life) Karma() []KarmaDebt { return slices.Clone(l.karma) }

// KarmaLines is the ledger as the player reads it. A Soul that carries no past-life memory (Meng Po's soup) does not
// remember the debts of earlier Lives: they are left out and only counted (forgotten), though they still come due.
func (l *Life) KarmaLines() (lines []KarmaLine, forgotten int) {
	for _, d := range l.karma {
		k := l.c.Karma[d.Kind]
		if k == nil {
			continue
		}
		past := d.Life < l.lifeNo
		if past && l.memory == 0 {
			forgotten++
			continue
		}
		lines = append(lines, KarmaLine{Kind: d.Kind, Text: k.Text, Past: past})
	}
	return lines, forgotten
}

// carriedKarma is what the Soul carries into Life number next: the open debts that have not waited their kind's
// number of Lives yet.
func carriedKarma(c *content.Bundle, open []KarmaDebt, next int) []KarmaDebt {
	var out []KarmaDebt
	for _, d := range open {
		if k := c.Karma[d.Kind]; k != nil && next-d.Life <= k.Lives {
			out = append(out, d)
		}
	}
	return out
}
