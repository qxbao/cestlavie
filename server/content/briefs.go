package content

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// Card review states (docs/game-design.md, Content: content pipeline). Release builds accept only Reviewed.
const (
	StatusDraft    = "draft"    // newly written
	StatusChecked  = "checked"  // passed the machine checks and the AI wording/accuracy pass
	StatusReviewed = "reviewed" // approved by a human
)

// Periods are the six periods of a bucket (Territory × period), as they appear in brief file names.
var Periods = []string{"1850-1900", "1900-1945", "1945-1975", "1975-2000", "2000-2025", "2025-2075"}

// CardMeta is carried by every card (events, quest steps, crossings): where it is in the review pipeline,
// whether it touches a sensitive subject (reviewed 100% by a human) and the fact brief it follows.
type CardMeta struct {
	Status    string `yaml:"status"`    // draft | reviewed
	Sensitive bool   `yaml:"sensitive"` // Vietnamese politics, religion, sex, children, genocide
	Brief     string `yaml:"brief"`     // brief id "<territory>/<period>" (optional)
	// Scene tags (optional) add to the scene inferred for the card; each must be in the vocabulary of scene_vocab.yml.
	Scene []string `yaml:"scene"`
}

// Fact is one sourced historical fact of a brief.
type Fact struct {
	Text   string `yaml:"text"`
	Source string `yaml:"source"`
}

// Brief is the set of sourced facts the cards of one bucket (Territory × period) must follow.
type Brief struct {
	ID    string `yaml:"-"` // "<territory>/<period>", from the file path
	Facts []Fact `yaml:"facts"`
}

// Brief looks a brief up by id (nil if unknown).
func (b *Bundle) Brief(id string) *Brief { return b.briefs[id] }

// Briefs lists the briefs ordered by id.
func (b *Bundle) Briefs() []*Brief {
	out := make([]*Brief, 0, len(b.briefs))
	for _, br := range b.briefs {
		out = append(out, br)
	}
	slices.SortFunc(out, func(x, y *Brief) int { return strings.Compare(x.ID, y.ID) })
	return out
}

// loadBriefs reads briefs/<territory>/<period>.yml. World must already be loaded.
func (b *Bundle) loadBriefs(files map[string][]byte, add func(file string, err error)) {
	b.briefs = map[string]*Brief{}
	names := make([]string, 0)
	for name := range files {
		if strings.HasPrefix(name, "briefs/") {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		parts := strings.Split(strings.TrimSuffix(name, path.Ext(name)), "/")
		if len(parts) != 3 {
			add(name, fmt.Errorf("a brief lives at briefs/<territory>/<period>.yml"))
			continue
		}
		terr, period := parts[1], parts[2]
		if b.World != nil && b.World.Territory(terr) == nil {
			add(name, fmt.Errorf("brief of unknown Territory %q", terr))
		}
		if !slices.Contains(Periods, period) {
			add(name, fmt.Errorf("brief period %q is not one of %s", period, strings.Join(Periods, ", ")))
		}
		br := &Brief{ID: terr + "/" + period}
		if err := decode(files[name], br); err != nil {
			add(name, err)
			continue
		}
		if len(br.Facts) == 0 {
			add(name, fmt.Errorf("brief has no facts"))
		}
		for i, f := range br.Facts {
			if strings.TrimSpace(f.Text) == "" {
				add(name, fmt.Errorf("fact %d has no text", i))
			}
			if strings.TrimSpace(f.Source) == "" {
				add(name, fmt.Errorf("fact %d has no source", i))
			}
		}
		b.briefs[br.ID] = br
	}
}

// checkMeta validates the review fields of one card; what names it in errors ("event \"x\"").
func (b *Bundle) checkMeta(what string, m CardMeta) []error {
	var errs []error
	if !ValidStatus(m.Status) {
		errs = append(errs, fmt.Errorf("%s: status %q must be %q, %q or %q", what, m.Status, StatusDraft, StatusChecked, StatusReviewed))
	}
	if m.Brief != "" && b.briefs[m.Brief] == nil {
		errs = append(errs, fmt.Errorf("%s: broken reference brief=%q", what, m.Brief))
	}
	errs = append(errs, b.checkSceneTags(what, m.Scene)...)
	return errs
}

// ValidStatus reports whether s is a card review state.
func ValidStatus(s string) bool {
	return s == StatusDraft || s == StatusChecked || s == StatusReviewed
}
