package content

import (
	"fmt"
	"slices"
	"strings"
)

// AssistedDying is the data of assisted dying (ADR 0013 decision 10): where and when the law allows it, and the
// planned card that offers it. A Territory with no law here does not allow it (Vietnam, China, India, Russia and,
// as of 2025, the UK). The shares are estimates, marked as such in each law's note.
type AssistedDying struct {
	// Laws are checked per Territory: the one with the latest FromYear not after the year applies. Share is the
	// fraction of the Territory's Lives that live where the law allows it (the USA has it state by state).
	Laws []AssistedLaw `yaml:"laws"`
	// Card is the planned card that offers it; the engine plans it AfterYears after an illness arc is named (the card
	// plans itself again when the answer is "not now").
	Card       string `yaml:"card"`
	AfterYears int    `yaml:"after_years"`
}

// AssistedLaw is one step of a Territory's law.
type AssistedLaw struct {
	Territory string  `yaml:"territory"`
	FromYear  int     `yaml:"from_year"`
	Share     float64 `yaml:"share"` // 0 repeals it
	Note      string  `yaml:"note"`  // where the figure comes from; an estimate when it says so
}

// LawShare returns the share of the Territory's Lives living under a law that allows assisted dying in year.
func (a *AssistedDying) LawShare(territory string, year int) float64 {
	share, from := 0.0, -1
	for _, l := range a.Laws {
		if l.Territory == territory && l.FromYear <= year && l.FromYear > from {
			share, from = l.Share, l.FromYear
		}
	}
	return share
}

// eventLines are the player-facing lines of an event, for the method-word check.
func eventLines(e *Event) []string {
	lines := []string{e.Title, e.Text}
	for i := range e.Outcomes {
		lines = append(lines, e.Outcomes[i].Text)
	}
	for _, c := range e.Choices {
		lines = append(lines, c.Label)
		for i := range c.Outcomes {
			lines = append(lines, c.Outcomes[i].Text)
		}
	}
	return lines
}

// checkAssistedDying enforces the rule on an outcome that ends the Life by choice: it is assisted dying only, on a
// decision card whose `when` needs a lawful place, adulthood and an illness arc, and the card offers a way to keep
// living.
func (b *Bundle) checkAssistedDying(e *Event) []error {
	var errs []error
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("event %q: "+format, append([]any{e.ID}, a...)...))
	}
	dying := 0
	count := func(o *Outcome) {
		if o.Death == "" {
			return
		}
		if o.Death == ExecutionCause { // the state's doing, not the player's: only with the loss of an Office
			if !o.Bad || o.Office == nil || o.Office.Do != OfficeLose {
				bad("death %q needs a bad outcome that also loses the Office (office: {do: lose})", o.Death)
			}
			return
		}
		dying++
		if o.Death != AssistedDyingCause {
			bad("death %q is not allowed: only %q ends a Life by choice", o.Death, AssistedDyingCause)
		}
		if !slices.Contains(o.Deeds, AssistedDyingCause) {
			bad("an outcome with death %q must record the %q Deed", o.Death, AssistedDyingCause)
		}
	}
	for i := range e.Outcomes {
		count(&e.Outcomes[i])
	}
	free := 0
	for _, c := range e.Choices {
		before := dying
		for i := range c.Outcomes {
			count(&c.Outcomes[i])
		}
		if dying == before {
			free++
		}
	}
	if dying == 0 {
		return errs
	}
	if len(e.Outcomes) > 0 || len(e.Choices) == 0 {
		bad("assisted dying must be a choice on a decision card, never an automatic outcome")
	}
	if free == 0 {
		bad("assisted dying needs at least one choice that keeps the Life going")
	}
	for _, need := range []string{"assisted_dying", "age >= 18", "facts.illness"} {
		if !strings.Contains(e.When, need) {
			bad("a card with assisted dying must have `%s` in its when", need)
		}
	}
	if !e.Planned {
		bad("a card with assisted dying must be planned (offered only by the illness arc)")
	}
	if !e.Sensitive {
		bad("a card with assisted dying must be sensitive: true")
	}
	return errs
}

// checkAssistedDyingConfig validates life.yml `assisted_dying`.
func (b *Bundle) checkAssistedDyingConfig(add func(file string, err error)) {
	a := &b.Life.AssistedDying
	bad := func(format string, args ...any) { add("life.yml", fmt.Errorf("assisted_dying: "+format, args...)) }
	for _, l := range a.Laws {
		if b.World != nil && b.World.Territory(l.Territory) == nil {
			bad("unknown Territory %q", l.Territory)
		}
		if l.Share < 0 || l.Share > 1 {
			bad("%s %d: share %v is outside [0,1]", l.Territory, l.FromYear, l.Share)
		}
	}
	if a.Card == "" {
		if len(a.Laws) > 0 {
			bad("laws need a card")
		}
		return
	}
	if e := b.byID[a.Card]; e == nil || !e.Planned {
		bad("card %q must be a planned event", a.Card)
	}
	if a.AfterYears < 0 {
		bad("after_years must be >= 0")
	}
}
