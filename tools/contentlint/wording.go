package main

import (
	_ "embed"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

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
			re, err := regexp.Compile("(?i)" + s)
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

func (r *wordingRule) guarded(when string) bool {
	for _, g := range r.guards {
		if g.MatchString(when) {
			return true
		}
	}
	return false
}

// Wording checks every Life card (events with their choices, Moments) against the rules.
func Wording(b *content.Bundle) ([]WordingFinding, error) {
	rules, err := loadWordingRules(wordingYAML)
	if err != nil {
		return nil, err
	}
	var out []WordingFinding
	check := func(card, where, line, when string, ageGuarded bool) {
		for _, r := range rules {
			if strings.HasPrefix(when, "false") || r.allowed(card) || !r.hit(line) || r.guarded(when) || r.AgeGuard && ageGuarded {
				continue
			}
			out = append(out, WordingFinding{Rule: r.ID, Card: card, Where: where, Line: line, Enforce: r.Enforce})
		}
	}
	for _, e := range b.Events {
		if len(e.Realms) > 0 {
			continue
		}
		check(e.ID, "text", e.Text, e.When, false)
		for _, o := range e.Outcomes {
			check(e.ID, "outcome", o.Text, e.When, false)
		}
		for _, c := range e.Choices {
			when := e.When + " && " + c.When
			check(e.ID, "choice "+c.ID, c.Label, when, false)
			for _, o := range c.Outcomes {
				check(e.ID, "choice "+c.ID, o.Text, when, false)
			}
		}
	}
	for _, m := range b.Moments {
		aged := len(m.Ages) == 2 && m.Ages[1] <= 18
		check(m.ID, "moment", m.Text, m.When, aged)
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
