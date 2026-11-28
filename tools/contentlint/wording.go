package main

import (
	_ "embed"
	"fmt"
	"io"
	"maps"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
)

// Wording lint (ADR 0013): lines whose wording contradicts their `when`, from a data table (wording.yml).

//go:embed wording.yml
var wordingYAML []byte

type wordingRule struct {
	ID       string   `yaml:"id"`
	Note     string   `yaml:"note"`
	Phrases  []string `yaml:"phrases"`
	Skip     []string `yaml:"skip_phrases"`
	Context  []string `yaml:"context"` // when set, the line must also match one of these
	Guards   []string `yaml:"guards"`
	AgeGuard bool     `yaml:"age_guard"`
	Allow    []string `yaml:"allow"`
	Enforce  bool     `yaml:"enforce"`
	phrases  []*regexp.Regexp
	skip     []*regexp.Regexp
	context  []*regexp.Regexp
	guards   []*regexp.Regexp
}

// WordingFinding is one line whose wording needs a guard it does not have.
type WordingFinding struct {
	Rule, Card, Where, Line string
	Enforce                 bool
}

func loadWordingRules(raw []byte) ([]*wordingRule, error) {
	var f struct {
		Rules []*wordingRule `yaml:"rules"`
	}
	if err := yaml.Unmarshal(raw, &f); err != nil {
		return nil, err
	}
	compile := func(src []string) ([]*regexp.Regexp, error) {
		var out []*regexp.Regexp
		for _, s := range src {
			re, err := regexp.Compile(s)
			if err != nil {
				return nil, err
			}
			out = append(out, re)
		}
		return out, nil
	}
	for _, r := range f.Rules {
		var err error
		if r.phrases, err = compile(r.Phrases); err != nil {
			return nil, fmt.Errorf("wording rule %q: %w", r.ID, err)
		}
		if r.skip, err = compile(r.Skip); err != nil {
			return nil, fmt.Errorf("wording rule %q: %w", r.ID, err)
		}
		if r.context, err = compile(r.Context); err != nil {
			return nil, fmt.Errorf("wording rule %q: %w", r.ID, err)
		}
		if r.guards, err = compile(r.Guards); err != nil {
			return nil, fmt.Errorf("wording rule %q: %w", r.ID, err)
		}
	}
	return f.Rules, nil
}

func (r *wordingRule) allowed(id string) bool {
	for _, a := range r.Allow {
		if a == id || strings.HasSuffix(a, "*") && strings.HasPrefix(id, strings.TrimSuffix(a, "*")) {
			return true
		}
	}
	return false
}

// hit reports whether the line uses a phrase of the rule. text must be lower case: the expressions are
// compiled without (?i) (case folding made them several times slower) and are written in lower case.
func (r *wordingRule) hit(text string) bool {
	for _, s := range r.skip {
		text = s.ReplaceAllString(text, " ")
	}
	matched := false
	for _, p := range r.phrases {
		if p.MatchString(text) {
			matched = true
		}
	}
	if !matched || len(r.context) == 0 {
		return matched
	}
	for _, c := range r.context {
		if c.MatchString(text) {
			return true
		}
	}
	return false
}

// guarded reports whether the (lower case) `when` carries a guard of the rule.
func (r *wordingRule) guarded(when string) bool {
	for _, g := range r.guards {
		if g.MatchString(when) {
			return true
		}
	}
	return false
}

// wordingItem is one line to check with the `when` that guards it.
type wordingItem struct {
	card, where, line, when string
	ageGuarded              bool
}

// Wording checks every Life card (events with their choices, Moments) against the rules.
func Wording(b *content.Bundle) ([]WordingFinding, error) {
	rules, err := loadWordingRules(wordingYAML)
	if err != nil {
		return nil, err
	}
	var items []wordingItem
	for _, e := range b.Events {
		if len(e.Realms) > 0 {
			continue
		}
		items = append(items, wordingItem{e.ID, "text", e.Text, e.When, false})
		for _, o := range e.Outcomes {
			items = append(items, wordingItem{e.ID, "outcome", o.Text, e.When, false})
		}
		for _, c := range e.Choices {
			when := e.When + " && " + c.When
			items = append(items, wordingItem{e.ID, "choice " + c.ID, c.Label, when, false})
			for _, o := range c.Outcomes {
				items = append(items, wordingItem{e.ID, "choice " + c.ID, o.Text, when, false})
			}
		}
	}
	for _, m := range b.Moments {
		items = append(items, wordingItem{m.ID, "moment", m.Text, m.When, len(m.Ages) == 2 && m.Ages[1] <= 18})
	}
	// The lines are independent and the regular expressions slow, so the items are checked in parallel chunks
	// whose findings are joined in item order (the result is the same as one sequential pass).
	const chunk = 256
	chunks := make([][]WordingFinding, (len(items)+chunk-1)/chunk)
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	for ci := range chunks {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			for _, it := range items[ci*chunk : min((ci+1)*chunk, len(items))] {
				if strings.HasPrefix(it.when, "false") {
					continue
				}
				line, when := strings.ToLower(it.line), strings.ToLower(it.when)
				for _, r := range rules {
					if r.allowed(it.card) || !r.hit(line) || r.guarded(when) || r.AgeGuard && it.ageGuarded {
						continue
					}
					chunks[ci] = append(chunks[ci], WordingFinding{Rule: r.ID, Card: it.card, Where: it.where, Line: it.line, Enforce: r.Enforce})
				}
			}
		}()
	}
	wg.Wait()
	var out []WordingFinding
	for _, c := range chunks {
		out = append(out, c...)
	}
	slices.SortStableFunc(out, func(a, b WordingFinding) int {
		return strings.Compare(a.Rule+" "+a.Card, b.Rule+" "+b.Card)
	})
	return out, nil
}

// reportWording prints the findings (every one when verbose, else only the enforced ones and a count per
// rule) and returns the number of enforced ones.
func reportWording(b *content.Bundle, w io.Writer, verbose bool) (int, error) {
	found, err := Wording(b)
	if err != nil {
		return 0, err
	}
	counts := map[string]int{}
	enforced := 0
	for _, f := range found {
		level := "WARN"
		if f.Enforce {
			level, enforced = "ERROR", enforced+1
		} else {
			counts[f.Rule]++
		}
		if verbose || f.Enforce {
			fmt.Fprintf(w, "%s wording %s: %q (%s) %q\n", level, f.Rule, f.Card, f.Where, f.Line)
		}
	}
	if !verbose {
		for _, id := range slices.Sorted(maps.Keys(counts)) {
			fmt.Fprintf(w, "WARN wording %s: %d lines without a guard (-wording lists them)\n", id, counts[id])
		}
	}
	return enforced, nil
}
