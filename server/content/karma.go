package content

import (
	"fmt"
	"slices"
)

// The Karma Ledger (ADR 0028, content/karma.yml): debts and favours a Soul carries between Lives. An outcome writes
// one (`karma: {add: <kind>}`); in a later Life, every card reads the open ones as `karma.<kind>`, so a card written
// for the debt can come due there, tied to a person of that Life; its outcome settles it (`karma: {settle: <kind>}`).
// An unsettled debt waits `lives` Lives, then lapses.

// KarmaKind is one kind of debt or favour.
type KarmaKind struct {
	Text  string `yaml:"text"`  // the ledger line the player reads (Vietnamese)
	Lives int    `yaml:"lives"` // how many later Lives it waits before it lapses
}

// KarmaHook is the `karma` outcome hook.
type KarmaHook struct {
	Add    string `yaml:"add"`
	Settle string `yaml:"settle"`
}

type karmaFile struct {
	Kinds map[string]*KarmaKind `yaml:"kinds"`
}

// KarmaKindIDs returns the declared kinds in id order.
func (b *Bundle) KarmaKindIDs() []string {
	ids := make([]string, 0, len(b.Karma))
	for id := range b.Karma {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func (b *Bundle) loadKarma(raw []byte, bad func(error)) {
	if raw == nil {
		return
	}
	var f karmaFile
	if err := decode(raw, &f); err != nil {
		bad(err)
		return
	}
	b.Karma = f.Kinds
	for id, k := range f.Kinds {
		if k == nil || k.Text == "" || k.Lives < 1 {
			bad(fmt.Errorf("kind %q needs a text and lives of at least 1", id))
		}
	}
}

// checkKarmaHook validates an outcome's karma hook.
func (b *Bundle) checkKarmaHook(h *KarmaHook, afterlife bool) error {
	if h == nil {
		return nil
	}
	switch {
	case afterlife:
		return fmt.Errorf("karma requires a Life card")
	case h.Add == "" && h.Settle == "":
		return fmt.Errorf("karma needs add or settle")
	case h.Add != "" && b.Karma[h.Add] == nil:
		return fmt.Errorf("broken reference karma.add=%q", h.Add)
	case h.Settle != "" && b.Karma[h.Settle] == nil:
		return fmt.Errorf("broken reference karma.settle=%q", h.Settle)
	}
	return nil
}
