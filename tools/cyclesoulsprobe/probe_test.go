// Loại đầu vào: thẻ mới của phase 5a trong content/ (thẻ sự kiện, bước nhiệm vụ, chuyến sang dương gian, Dị thường) so với mốc trước phase, tên hiển thị Phụng tự (Veneration) trong nội dung hoặc giao diện web, nhãn giao diện Biên niên sử (Chronicle) trong web/src, chính tả tiếng Việt của thẻ mới (dấu kiểu mới hòa/khỏe/thủy, không chen thuật ngữ tiếng Anh, không "hiếp")
//
// Black-box probe for phase 5a (Cycle & Souls). It reads the committed content/ tree generically as
// YAML and the web sources as text; it does not assume file names, card ids or keys of the new
// content. A card is a YAML mapping that carries `status` itself or inherits it from an enclosing
// item, or a top-level item of content/events/; a card is new when its id did not exist anywhere in
// content/ at the commit the phase started from. status / scene may be inherited from an enclosing
// item. Status may be draft or reviewed (a human may have approved a card since).
package cyclesoulsprobe_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"gopkg.in/yaml.v3"
)

const (
	root = "../.."
	// The commit phase 5a started from: cards whose id existed there are not new.
	baseCommit = "80b00a12b216e88ba424ec5afbfca92bc25b292d"
)

type card struct {
	file   string
	id     string
	status string
	scene  []string
	texts  []string // player-facing strings inside the card
}

var textKeys = map[string]bool{
	"title": true, "text": true, "label": true, "why": true, "name": true,
	"figure_text": true, "cost_text": true,
}

// skipped content directories: no cards there.
func skipDir(rel string) bool {
	for _, p := range []string{"schema", "world", "reviews", "briefs", "moments"} {
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

func scalar(m *yaml.Node, key string) *yaml.Node {
	if m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func sceneOf(n *yaml.Node) []string {
	s := scalar(n, "scene")
	if s == nil {
		return nil
	}
	var out []string
	if s.Kind == yaml.SequenceNode {
		for _, e := range s.Content {
			out = append(out, e.Value)
		}
	} else if s.Value != "" {
		out = append(out, s.Value)
	}
	return out
}

func collectTexts(n *yaml.Node, out *[]string) {
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i].Value, n.Content[i+1]
			if textKeys[k] && v.Kind == yaml.ScalarNode {
				*out = append(*out, v.Value)
				continue
			}
			collectTexts(v, out)
		}
	case yaml.SequenceNode, yaml.DocumentNode:
		for _, e := range n.Content {
			collectTexts(e, out)
		}
	}
}

// walk finds the cards of one YAML document.
func walk(n *yaml.Node, file string, topEvent bool, status string, scene []string, out *[]card) {
	switch n.Kind {
	case yaml.DocumentNode:
		for _, e := range n.Content {
			walk(e, file, topEvent, status, scene, out)
		}
	case yaml.SequenceNode:
		for _, e := range n.Content {
			walk(e, file, topEvent, status, scene, out)
		}
	case yaml.MappingNode:
		own := false
		if s := scalar(n, "status"); s != nil && s.Kind == yaml.ScalarNode {
			status, own = s.Value, true
		}
		if sc := sceneOf(n); len(sc) > 0 {
			scene = sc
		}
		id := scalar(n, "id")
		hasText := scalar(n, "text") != nil || scalar(n, "title") != nil || scalar(n, "figure_text") != nil
		if id != nil && hasText && (own || topEvent || status != "") {
			c := card{file: file, id: id.Value, status: status, scene: scene}
			collectTexts(n, &c.texts)
			*out = append(*out, c)
			return // a card's choices and outcomes belong to it
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			walk(n.Content[i+1], file, false, status, scene, out)
		}
	}
}

func parseCards(t *testing.T, rel string, raw []byte) []card {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	var out []card
	topEvent := strings.HasPrefix(rel, "events/")
	if doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 && doc.Content[0].Kind == yaml.SequenceNode && topEvent {
		for _, e := range doc.Content[0].Content {
			walk(e, rel, true, "", nil, &out)
		}
		return out
	}
	walk(&doc, rel, false, "", nil, &out)
	return out
}

func currentCards(t *testing.T) []card {
	t.Helper()
	dir := filepath.Join(root, "content")
	var out []card
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yml") {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if skipDir(rel) {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out = append(out, parseCards(t, rel, raw)...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func git(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("git %v unavailable (%v): the base commit is needed to tell new cards apart", args, err)
	}
	return out
}

// baseIDs are the ids of every card in content/ at the base commit.
func baseIDs(t *testing.T) map[string]bool {
	t.Helper()
	ids := map[string]bool{}
	for _, f := range strings.Split(strings.TrimSpace(string(git(t, "ls-tree", "-r", "--name-only", baseCommit, "content/"))), "\n") {
		rel := strings.TrimPrefix(f, "content/")
		if !strings.HasSuffix(rel, ".yml") || skipDir(rel) {
			continue
		}
		for _, c := range parseCards(t, rel, git(t, "show", baseCommit+":"+f)) {
			ids[c.id] = true
		}
	}
	return ids
}

func newCards(t *testing.T) []card {
	t.Helper()
	base := baseIDs(t)
	var out []card
	for _, c := range currentCards(t) {
		if !base[c.id] {
			out = append(out, c)
		}
	}
	return out
}

var englishTerm = regexp.MustCompile(`(?i)\b(veneration|chronicle|souls?|legacy|heat|figures?|afterlife|bless(ed|ing)?|haunt(ed|ing)?|anomal(y|ies)|dissolution|abiding|lineage|realm|faith|wealth|renown|devotion|karma)\b`)

// oldToneMark reports a word written in the old tone-mark style (hoà, khoẻ, thuỷ) instead of the
// modern one (hòa, khỏe, thủy): an open oa/oe/uy syllable with the mark on its second vowel.
func oldToneMark(word string) bool {
	r := []rune(strings.ToLower(word))
	if len(r) < 2 {
		return false
	}
	a, b := r[len(r)-2], r[len(r)-1]
	switch {
	case a == 'o' && strings.ContainsRune("àáảãạèéẻẽẹ", b):
		return true
	case a == 'u' && strings.ContainsRune("ỳýỷỹỵ", b):
		return len(r) < 3 || r[len(r)-3] != 'q' // quý is the same in both styles
	}
	return false
}

func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) })
}

var rape = regexp.MustCompile(`(?i)(^|[^\p{L}])hiếp`)
var bully = regexp.MustCompile(`(?i)ăn hiếp`)

func TestCycleSoulsContentProbe(t *testing.T) {
	t.Run("thẻ mới của phase 5a: có thẻ, đủ trạng thái và thẻ cảnh", func(t *testing.T) {
		cards := newCards(t)
		if len(cards) == 0 {
			t.Fatal("phase 5a adds no new card to content/ (Veneration, bless/haunt, familiar-Soul Anomalies need player text)")
		}
		for _, c := range cards {
			if c.status != "draft" && c.status != "checked" && c.status != "reviewed" {
				t.Errorf("%s: new card %q has status %q (want draft, or reviewed once a human approved it)", c.file, c.id, c.status)
			}
			if len(c.scene) == 0 {
				t.Errorf("%s: new card %q carries no scene tags", c.file, c.id)
			}
		}
	})

	t.Run("chính tả tiếng Việt của thẻ mới", func(t *testing.T) {
		for _, c := range newCards(t) {
			for _, s := range c.texts {
				if m := englishTerm.FindString(s); m != "" {
					t.Errorf("%s: card %q puts the English term %q in player text: %q", c.file, c.id, m, s)
				}
				for _, w := range words(s) {
					if oldToneMark(w) {
						t.Errorf("%s: card %q uses the old tone-mark style %q (write hòa, khỏe, thủy): %q", c.file, c.id, w, s)
					}
				}
				if rape.MatchString(bully.ReplaceAllString(s, "")) {
					t.Errorf("%s: card %q uses \"hiếp\" outside \"ăn hiếp\": %q", c.file, c.id, s)
				}
			}
		}
	})

	t.Run("tên hiển thị Phụng tự (Veneration) có trong nội dung hoặc giao diện", func(t *testing.T) {
		if !anySource(t, "phụng tự", filepath.Join(root, "content"), filepath.Join(root, "web", "src")) {
			t.Fatal(`the Veneration resource is never shown to the player under its in-game name "Phụng tự" (GLOSSARY.md)`)
		}
	})

	t.Run("nhãn giao diện Biên niên sử (Chronicle) trong web", func(t *testing.T) {
		if !anySource(t, "biên niên sử", filepath.Join(root, "web", "src")) {
			t.Fatal(`the web app has no Chronicle UI labelled "Biên niên sử" (GLOSSARY.md)`)
		}
	})
}

// anySource reports whether a non-test, non-generated source file under dirs contains needle
// (case-insensitive).
func anySource(t *testing.T, needle string, dirs ...string) bool {
	t.Helper()
	found := false
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || found {
				return err
			}
			if d.IsDir() {
				if n := d.Name(); n == "gen" || n == "node_modules" || n == "schema" || n == "reviews" {
					return filepath.SkipDir
				}
				return nil
			}
			n := d.Name()
			if strings.Contains(n, ".test.") || strings.Contains(n, "_test.") {
				return nil
			}
			switch filepath.Ext(n) {
			case ".yml", ".yaml", ".ts", ".tsx", ".json":
			default:
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if strings.Contains(strings.ToLower(string(raw)), needle) {
				found = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return found
}
