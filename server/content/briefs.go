package content

import (
	"fmt"
	"path"
	"slices"
	"strconv"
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
	// Heavy lists the heavy subjects the card touches (HeavyTags). "Bớt cảnh nặng" skips the card, help lines show
	// beside it, and shares may leave it out (content/safety.yml).
	Heavy []string `yaml:"heavy"`
	// Scene tags (optional) add to the scene inferred for the card; each must be in the vocabulary of scene_vocab.yml.
	Scene []string `yaml:"scene"`
}

// Fact is one sourced historical fact of a brief.
type Fact struct {
	Text   string       `yaml:"text"`
	Source string       `yaml:"source"`
	Note   *HistoryNote `yaml:"note,omitempty"`
}

// HistoryNote is a player-facing translation of a sourced brief fact.
type HistoryNote struct {
	ID        string `yaml:"id"`
	Status    string `yaml:"status"`
	Text      string `yaml:"text"`
	Sensitive bool   `yaml:"sensitive,omitempty"`
	Source    string `yaml:"-"`
}

type notePeriod struct {
	from, to int
	notes    []HistoryNote
}

// HistoryNotes returns the notes whose inclusive brief periods cover this Residence and year.
func (b *Bundle) HistoryNotes(territory string, year int) []HistoryNote {
	var notes []HistoryNote
	for _, p := range b.notePeriods[territory] {
		if p.from <= year && year <= p.to {
			if notes == nil {
				notes = p.notes
			} else {
				notes = slices.Concat(notes, p.notes)
			}
		}
	}
	return notes
}

// Brief is the set of sourced facts the cards of one bucket (Territory × period) must follow.
type Brief struct {
	ID    string `yaml:"-"` // "<territory>/<period>", from the file path
	Facts []Fact `yaml:"facts"`
	// Natives lists the Territories of birth whose Lives the brief's cards are written for (India: india; Vietnam:
	// its four Territories). A Life born elsewhere that lives in the Territory draws only the brief's defining
	// (major) cards. Empty: every Life living there draws them (ADR 0007).
	Natives []string `yaml:"natives"`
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
	b.notePeriods = map[string][]notePeriod{}
	noteIDs := map[string]bool{}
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
			continue
		}
		br := &Brief{ID: terr + "/" + period}
		if err := decode(files[name], br); err != nil {
			add(name, err)
			continue
		}
		if len(br.Facts) == 0 {
			add(name, fmt.Errorf("brief has no facts"))
		}
		for _, n := range br.Natives {
			if b.World != nil && b.World.Territory(n) == nil {
				add(name, fmt.Errorf("natives: unknown Territory %q", n))
			}
		}
		if len(br.Natives) > 0 && !slices.Contains(br.Natives, terr) {
			add(name, fmt.Errorf("natives must include the brief's own Territory %q", terr))
		}
		from, to, _ := strings.Cut(period, "-")
		start, _ := strconv.Atoi(from)
		end, _ := strconv.Atoi(to)
		p := notePeriod{from: start, to: end}
		for i, f := range br.Facts {
			if strings.TrimSpace(f.Text) == "" {
				add(name, fmt.Errorf("fact %d has no text", i))
			}
			if strings.TrimSpace(f.Source) == "" {
				add(name, fmt.Errorf("fact %d has no source", i))
			}
			if note := f.Note; note != nil {
				if !strings.HasPrefix(note.ID, "history-") || noteIDs[note.ID] {
					add(name, fmt.Errorf("history note %q needs a unique id starting with history-", note.ID))
				}
				noteIDs[note.ID] = true
				if !ValidStatus(note.Status) || strings.TrimSpace(note.Text) == "" {
					add(name, fmt.Errorf("history note %q needs review status and text", note.ID))
				}
				note.Source = f.Source
				p.notes = append(p.notes, *note)
			}
		}
		b.briefs[br.ID] = br
		if len(p.notes) > 0 {
			b.notePeriods[terr] = append(b.notePeriods[terr], p)
		}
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
