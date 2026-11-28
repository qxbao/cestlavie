// Package review lists the cards of content/ with their review state and writes review decisions back.
// It is the shared core of tools/contentreview, the release check of contentlint and the dev-only
// review API, so all three see the same cards. It works on the YAML files directly (not on the
// loaded Bundle) because a decision must edit the card's own file.
package review

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"cestlavie/server/content"
)

// Unbucketed is the bucket of cards that follow no brief.
const Unbucketed = "unbucketed"

// Card is one reviewable content item.
type Card struct {
	Key       string `json:"key"`  // event id, or "<role>/<quest>/<step>" / "<role>/<crossing>"
	Kind      string `json:"kind"` // event | moment | afterlife_moment | step | crossing | history_note
	File      string `json:"file"` // slash path relative to the content directory
	Title     string `json:"title"`
	Status    string `json:"status"`
	Sensitive bool   `json:"sensitive"`
	Brief     string `json:"brief"`
	Bucket    string `json:"bucket"`
	Text      string `json:"text"` // the whole card in Vietnamese, compact
	// Body is the whole card as data (conditions, choices, outcomes with weights, effects and odds),
	// for the review page to lay out like an in-game card.
	Body map[string]any `json:"body"`
	line int            // line of the status value
}

// scanPaths are the files and directories holding cards.
var scanPaths = []string{"events", "moments", "afterlife", "investment.yml", "briefs"}

// List returns every card under dir (the content directory), ordered by file then position.
func List(dir string) ([]Card, error) {
	var cards []Card
	for _, sub := range scanPaths {
		var names []string
		err := filepath.WalkDir(filepath.Join(dir, sub), func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil // a content directory without afterlife/ or events/
			}
			if err != nil {
				return err
			}
			if !d.IsDir() && (path.Ext(p) == ".yml" || path.Ext(p) == ".yaml") {
				names = append(names, p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		slices.Sort(names)
		for _, p := range names {
			raw, err := os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			var doc yaml.Node
			if err := yaml.Unmarshal(raw, &doc); err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			rel, _ := filepath.Rel(dir, p)
			file := filepath.ToSlash(rel)
			if strings.HasPrefix(file, "briefs/") {
				notes, err := briefNoteCards(&doc, file)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", p, err)
				}
				cards = append(cards, notes...)
			} else {
				collect(&doc, nil, "", file, &cards)
			}
		}
	}
	return cards, nil
}

var textKeys = []string{"title", "name", "text", "label", "figure_text", "refused_text"}

// collect finds every mapping that carries a status key. ids are the ids of the enclosing mappings.
func collect(n *yaml.Node, ids []string, section, file string, out *[]Card) {
	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, c := range n.Content {
			collect(c, ids, section, file, out)
		}
	case yaml.MappingNode:
		id := ""
		var status *yaml.Node
		for i := 0; i+1 < len(n.Content); i += 2 {
			switch n.Content[i].Value {
			case "id":
				id = n.Content[i+1].Value
			case "status":
				status = n.Content[i+1]
			}
		}
		if id != "" {
			ids = append(slices.Clone(ids), id)
		}
		if status != nil && id != "" {
			key := strings.Join(ids, "/")
			if file == "investment.yml" {
				key = "investment:" + section + "/" + key
			}
			c := Card{Key: key, Kind: kindOf(section, file), File: file, Status: status.Value, line: status.Line}
			for i := 0; i+1 < len(n.Content); i += 2 {
				v := n.Content[i+1]
				switch n.Content[i].Value {
				case "title":
					c.Title = v.Value
				case "sensitive":
					c.Sensitive = v.Value == "true"
				case "brief":
					c.Brief = v.Value
				}
			}
			c.Bucket = Unbucketed
			if c.Brief != "" {
				c.Bucket = c.Brief
			}
			var b strings.Builder
			render(&b, n, 0)
			c.Text = b.String()
			_ = n.Decode(&c.Body) // aliases resolved; a card that does not decode keeps its Text
			*out = append(*out, c)
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			collect(n.Content[i+1], ids, n.Content[i].Value, file, out)
		}
	}
}

func kindOf(section, file string) string {
	if strings.HasPrefix(file, "moments/afterlife_") {
		return "afterlife_moment"
	}
	if strings.HasPrefix(file, "moments/") {
		return "moment"
	}
	switch section {
	case "steps":
		return "step"
	case "crossings":
		return "crossing"
	}
	return "event"
}

// render writes the player-facing strings of a card, with its choices and outcomes.
func render(b *strings.Builder, n *yaml.Node, depth int) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n.Kind != yaml.MappingNode {
		return
	}
	pad := strings.Repeat("  ", depth)
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		if v.Kind == yaml.AliasNode {
			v = v.Alias
		}
		switch {
		case slices.Contains(textKeys, k) && v.Kind == yaml.ScalarNode:
			fmt.Fprintf(b, "%s%s: %s\n", pad, k, v.Value)
		case (k == "choices" || k == "outcomes") && v.Kind == yaml.SequenceNode:
			fmt.Fprintf(b, "%s%s:\n", pad, k)
			for _, it := range v.Content {
				fmt.Fprintf(b, "%s -\n", pad)
				render(b, it, depth+1)
			}
		}
	}
}

// Find returns the card with the given key.
func Find(dir, key string) (Card, error) {
	cards, err := List(dir)
	if err != nil {
		return Card{}, err
	}
	for _, c := range cards {
		if c.Key == key {
			return c, nil
		}
	}
	return Card{}, fmt.Errorf("no card %q", key)
}

// statusLine matches the status of a card written on its own line or inside a one-line flow mapping
// ("- {id: x, status: draft, ...}"); only the status word is replaced.
var statusLine = regexp.MustCompile(`((?:^|[{,])\s*(?:- )?status:\s*)[a-z]+`)

// SetStatus sets a card's status in its file.
func SetStatus(dir, key, status string) error {
	return SetStatuses(dir, map[string]string{key: status})
}

// SetStatuses sets the status of many cards (key → status), reading the content once and writing each file
// once, so a bulk change costs one pass whatever the number of cards.
func SetStatuses(dir string, statuses map[string]string) error {
	for _, st := range statuses {
		if !content.ValidStatus(st) {
			return fmt.Errorf("invalid status %q", st)
		}
	}
	cards, err := List(dir)
	if err != nil {
		return err
	}
	byKey := make(map[string]Card, len(cards))
	for _, c := range cards {
		byKey[c.Key] = c
	}
	byFile := map[string][]Card{}
	for key := range statuses {
		c, ok := byKey[key]
		if !ok {
			return fmt.Errorf("no card %q", key)
		}
		byFile[c.File] = append(byFile[c.File], c)
	}
	for file, list := range byFile {
		p := filepath.Join(dir, filepath.FromSlash(file))
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.HasPrefix(file, "briefs/") {
			raw, err = updateBriefStatuses(raw, statuses)
			if err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
		} else {
			lines := bytes.Split(raw, []byte("\n"))
			for _, c := range list {
				i := c.line - 1
				if i < 0 || i >= len(lines) || !statusLine.Match(lines[i]) {
					return fmt.Errorf("%s:%d: cannot find the status line", c.File, c.line)
				}
				lines[i] = statusLine.ReplaceAll(lines[i], []byte("${1}"+statuses[c.Key]))
			}
			raw = bytes.Join(lines, []byte("\n"))
		}
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Verdict is one reviewer's decision on a card.
type Verdict struct {
	Card    string `yaml:"card" json:"card"`
	By      string `yaml:"by" json:"by"`           // ai | human
	Verdict string `yaml:"verdict" json:"verdict"` // ok | flag
	Note    string `yaml:"note,omitempty" json:"note,omitempty"`
}

var bucketPattern = regexp.MustCompile(`^(unbucketed|[a-z_]+/[0-9]{4}-[0-9]{4})$`)

// ValidBucket reports whether b is a bucket id (also guards against path tricks).
func ValidBucket(b string) bool { return bucketPattern.MatchString(b) }

func verdictFile(dir, bucket string) string {
	return filepath.Join(dir, "reviews", filepath.FromSlash(bucket)+".yml")
}

// Verdicts reads the review file of a bucket (none yet = empty).
func Verdicts(dir, bucket string) ([]Verdict, error) {
	if !ValidBucket(bucket) {
		return nil, fmt.Errorf("invalid bucket %q", bucket)
	}
	raw, err := os.ReadFile(verdictFile(dir, bucket))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var vs []Verdict
	return vs, yaml.Unmarshal(raw, &vs)
}

// Record stores a verdict in the review file of a bucket; a later verdict of the same reviewer on the
// same card replaces the earlier one.
func Record(dir, bucket string, v Verdict) error {
	return RecordMany(dir, bucket, []Verdict{v})
}

// RecordMany stores many verdicts in the review file of a bucket in one read-modify-write pass.
func RecordMany(dir, bucket string, verdicts []Verdict) error {
	if len(verdicts) == 0 {
		return nil
	}
	type key struct{ card, by string }
	latest := make(map[key]Verdict, len(verdicts))
	order := make([]key, 0, len(verdicts))
	for _, v := range verdicts {
		if v.Verdict != "ok" && v.Verdict != "flag" {
			return fmt.Errorf("verdict must be ok or flag")
		}
		if v.By != "ai" && v.By != "human" {
			return fmt.Errorf("by must be ai or human")
		}
		if v.Verdict == "flag" && strings.TrimSpace(v.Note) == "" {
			return fmt.Errorf("a flag needs a note")
		}
		k := key{v.Card, v.By}
		if _, ok := latest[k]; !ok {
			order = append(order, k)
		}
		latest[k] = v
	}
	vs, err := Verdicts(dir, bucket)
	if err != nil {
		return err
	}
	vs = slices.DeleteFunc(vs, func(o Verdict) bool {
		_, replace := latest[key{o.Card, o.By}]
		return replace
	})
	for _, k := range order {
		vs = append(vs, latest[k])
	}
	raw, err := yaml.Marshal(vs)
	if err != nil {
		return err
	}
	p := verdictFile(dir, bucket)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, append([]byte("# Review verdicts (generated by contentreview and the dev review page).\n"), raw...), 0o644)
}

// BriefFacts reads the brief of a bucket (nil if the bucket has none).
func BriefFacts(dir, bucket string) (*content.Brief, error) {
	if !ValidBucket(bucket) || bucket == Unbucketed {
		return nil, nil
	}
	raw, err := os.ReadFile(filepath.Join(dir, "briefs", filepath.FromSlash(bucket)+".yml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	b := &content.Brief{ID: bucket}
	return b, yaml.Unmarshal(raw, b)
}

// Print writes one bucket in the compact form meant for a reviewing agent: the brief, then every card.
func Print(dir, bucket string, w *strings.Builder) error {
	cards, err := List(dir)
	if err != nil {
		return err
	}
	brief, err := BriefFacts(dir, bucket)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "# bucket %s\n## brief\n", bucket)
	if brief == nil {
		w.WriteString("(none)\n")
	} else {
		for i, f := range brief.Facts {
			fmt.Fprintf(w, "F%d. %s [%s]\n", i+1, f.Text, f.Source)
		}
	}
	n := 0
	var body strings.Builder
	for _, c := range cards {
		if c.Bucket != bucket {
			continue
		}
		n++
		sens := ""
		if c.Sensitive {
			sens = " sensitive"
		}
		fmt.Fprintf(&body, "### %s (%s, %s%s)\n%s", c.Key, c.Kind, c.Status, sens, c.Text)
	}
	fmt.Fprintf(w, "## cards (%d)\n%s", n, body.String())
	return nil
}

// Group is the release-gate group of a card: its brief bucket, or its file when it follows no brief.
func Group(c Card) string {
	if c.Bucket != Unbucketed {
		return c.Bucket
	}
	return "file:" + c.File
}

// SampleShare is the share of a group's cards a human must approve before release (docs/game-design.md,
// Content pipeline).
const SampleShare = 0.2

// GateProblem is one reason the release gate is closed.
type GateProblem struct {
	Card, File, Reason string
}

// Gate applies the release rules to every card: a sensitive card must be human-reviewed; any other card
// must at least be checked; in each group at least SampleShare of the cards must be human-reviewed, and a
// group with a card whose latest human verdict is a flag must be reviewed in full.
func Gate(dir string, cards []Card) ([]GateProblem, error) {
	var out []GateProblem
	groups := map[string][]Card{}
	var order []string
	for _, c := range cards {
		g := Group(c)
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], c)
		switch {
		case c.Sensitive && c.Status != content.StatusReviewed:
			out = append(out, GateProblem{c.Key, c.File, "sensitive: needs a human review"})
		case c.Status == content.StatusDraft:
			out = append(out, GateProblem{c.Key, c.File, "draft: needs the AI pass (checked) or a human review"})
		}
	}
	for _, g := range order {
		list := groups[g]
		flagged, err := humanFlags(dir, list)
		if err != nil {
			return nil, err
		}
		reviewed := 0
		for _, c := range list {
			if c.Status == content.StatusReviewed {
				reviewed++
			}
		}
		if len(flagged) > 0 {
			for _, c := range list {
				if c.Status != content.StatusReviewed {
					out = append(out, GateProblem{c.Key, c.File, fmt.Sprintf("group %s has flagged cards (%s): review it in full", g, strings.Join(flagged, ", "))})
				}
			}
			continue
		}
		if need := int(math.Ceil(SampleShare * float64(len(list)))); reviewed < need {
			out = append(out, GateProblem{"", list[0].File, fmt.Sprintf("group %s: %d of %d cards human-reviewed, the sample needs %d", g, reviewed, len(list), need)})
		}
	}
	return out, nil
}

// humanFlags lists the cards of a group whose latest human verdict is a flag.
func humanFlags(dir string, list []Card) ([]string, error) {
	byBucket := map[string][]Verdict{}
	var out []string
	for _, c := range list {
		vs, ok := byBucket[c.Bucket]
		if !ok {
			var err error
			if vs, err = Verdicts(dir, c.Bucket); err != nil {
				return nil, err
			}
			byBucket[c.Bucket] = vs
		}
		for _, v := range vs {
			if v.Card == c.Key && v.By == "human" && v.Verdict == "flag" {
				out = append(out, c.Key)
			}
		}
	}
	return out, nil
}
