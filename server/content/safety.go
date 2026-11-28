package content

import (
	"fmt"
	"slices"
	"strings"
)

// Safety (ADR 0013 decision 10). A card or Moment may carry `heavy: [..]`, the heavy subjects it touches.
// The "Bớt cảnh nặng" setting skips every heavy card; help lines show beside the lines of the tags that need them;
// shares leave the lines of some tags out. The policy lists live in content/safety.yml and the help lines in
// content/helplines.yml, never in Go.

// The heavy tags a card may carry.
const (
	HeavySuicide        = "suicide"
	HeavySexualViolence = "sexual_violence"
	HeavyViolence       = "violence"
	HeavyDrugs          = "drugs"
	HeavyAbuse          = "abuse"
	HeavyDeathOfChild   = "death_of_child"
)

// HeavyTags lists every valid heavy tag.
var HeavyTags = []string{HeavySuicide, HeavySexualViolence, HeavyViolence, HeavyDrugs, HeavyAbuse, HeavyDeathOfChild}

// AssistedDyingCause is the death cause of a Life that chose assisted dying, and the Deed it records.
const AssistedDyingCause = "assisted_dying"

// SafetyPolicy is content/safety.yml.
type SafetyPolicy struct {
	// ShowHelpFor are the heavy tags beside whose lines the client shows the help-line box.
	ShowHelpFor []string `yaml:"show_help_for"`
	// HideInShares are the heavy tags whose lines never reach a share page or the shareable death record.
	HideInShares []string `yaml:"hide_in_shares"`
	// MethodWords may never appear in the text of a card tagged suicide or sexual_violence: such a card does not
	// show a method, and it is never a choice.
	MethodWords []string `yaml:"method_words"`
	// DeathHeavy maps a death cause to the heavy tags of its death line (for the help-line box).
	DeathHeavy map[string][]string `yaml:"death_heavy"`
}

// HelpLine is one help line. Exactly one of Number and URL may be empty; an entry with neither is a TODO that the
// release check refuses. Verified stays false until a human has checked the number against its own source.
type HelpLine struct {
	Name     string `yaml:"name"`
	Number   string `yaml:"number"`
	URL      string `yaml:"url"`
	Note     string `yaml:"note"`
	Verified bool   `yaml:"verified"`
}

// HelpLines is content/helplines.yml: lines for every Territory, plus the lines shown anywhere.
type HelpLines struct {
	// Note is shown above the lines (what the box is for).
	General     []HelpLine            `yaml:"general"`
	Territories map[string][]HelpLine `yaml:"territories"`
}

// For returns the help lines of a Territory: its own, then the general ones. With no Territory it returns every line
// of every Territory (the "⋯" menu, where the player's own country is not known), each once, then the general ones.
func (h *HelpLines) For(territory string) []HelpLine {
	if territory != "" {
		return slices.Concat(h.Territories[territory], h.General)
	}
	var out []HelpLine
	seen := map[HelpLine]bool{}
	for _, id := range sortedKeysOf(h.Territories) {
		for _, l := range h.Territories[id] {
			if !seen[l] {
				seen[l] = true
				out = append(out, l)
			}
		}
	}
	return slices.Concat(out, h.General)
}

// Unverified returns the entries a human has not verified yet (the release check lists them).
func (h *HelpLines) Unverified() []string {
	var out []string
	check := func(where string, l HelpLine) {
		if !l.Verified {
			out = append(out, where+": "+l.Name)
		}
	}
	for _, l := range h.General {
		check("general", l)
	}
	for _, id := range sortedKeysOf(h.Territories) {
		for _, l := range h.Territories[id] {
			check(id, l)
		}
	}
	return out
}

func sortedKeysOf[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// HasHeavy reports whether the tags include one of set.
func HasHeavy(tags, set []string) bool {
	for _, t := range tags {
		if slices.Contains(set, t) {
			return true
		}
	}
	return false
}

// HeavyOf returns the heavy tags of an event or Moment by card id (nil for an unknown or untagged id).
func (b *Bundle) HeavyOf(id string) []string {
	if e := b.byID[id]; e != nil {
		return e.Heavy
	}
	return b.heavyMoments[id]
}

func (b *Bundle) loadSafety(policy, lines []byte, add func(file string, err error)) {
	if policy != nil {
		if err := decode(policy, &b.Safety); err != nil {
			add("safety.yml", err)
		}
	}
	if lines != nil {
		if err := decode(lines, &b.Help); err != nil {
			add("helplines.yml", err)
		}
	}
	for _, list := range [][]string{b.Safety.ShowHelpFor, b.Safety.HideInShares} {
		for _, t := range list {
			if !slices.Contains(HeavyTags, t) {
				add("safety.yml", fmt.Errorf("unknown heavy tag %q", t))
			}
		}
	}
	for cause, tags := range b.Safety.DeathHeavy {
		if _, ok := b.Life.DeathCauses[cause]; !ok {
			add("safety.yml", fmt.Errorf("death_heavy: unknown death cause %q", cause))
		}
		for _, t := range tags {
			if !slices.Contains(HeavyTags, t) {
				add("safety.yml", fmt.Errorf("death_heavy: unknown heavy tag %q", t))
			}
		}
	}
	for id, list := range b.Help.Territories {
		if b.World != nil && b.World.Territory(id) == nil {
			add("helplines.yml", fmt.Errorf("unknown Territory %q", id))
		}
		for _, l := range list {
			if strings.TrimSpace(l.Name) == "" {
				add("helplines.yml", fmt.Errorf("%s: a help line needs a name", id))
			}
		}
	}
	for _, l := range b.Help.General {
		if strings.TrimSpace(l.Name) == "" {
			add("helplines.yml", fmt.Errorf("general: a help line needs a name"))
		}
	}
}

// checkHeavy validates the heavy tags of one card. A card tagged suicide or sexual_violence is never a choice
// (hasChoices) and its text (every player-facing line) names no method.
func (b *Bundle) checkHeavy(what string, tags []string, hasChoices bool, lines []string) []error {
	var errs []error
	for _, t := range tags {
		if !slices.Contains(HeavyTags, t) {
			errs = append(errs, fmt.Errorf("%s: unknown heavy tag %q", what, t))
		}
	}
	if !HasHeavy(tags, []string{HeavySuicide, HeavySexualViolence}) {
		return errs
	}
	if hasChoices {
		errs = append(errs, fmt.Errorf("%s: a card tagged suicide or sexual_violence must not offer choices", what))
	}
	for _, line := range lines {
		low := strings.ToLower(line)
		for _, w := range b.Safety.MethodWords {
			if strings.Contains(low, strings.ToLower(w)) {
				errs = append(errs, fmt.Errorf("%s: a card tagged suicide or sexual_violence must not name a method (%q)", what, w))
			}
		}
	}
	return errs
}
