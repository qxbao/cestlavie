// Loại đầu vào: nội dung Hậu kiếp đã commit của Vũ trụ quan Âm phủ – Lục đạo (Cõi giới: Thập Điện, Vọng Hương Đài, Uổng Tử Thành, Địa ngục 18 tầng, Ngạ quỷ, A-tu-la, Súc sinh, Thiên đình, cõi Tổ tiên, Tịnh độ), luật Phán xét theo Tôn giáo (Phật giáo, dân gian/thờ cúng tổ tiên, Hindu giáo), thang Vai trò (Âm phủ 6 bậc, thần dân gian 5 bậc, Thiên đình 3 bậc) kèm chuỗi nhiệm vụ và chuyến sang dương gian, nhân vật (Địa Tạng, Mạnh Bà, cầu Nại Hà), thẻ Hậu kiếp (số lượng ~200, trạng thái draft, thẻ cảnh, cờ sensitive), đồ thị đi lại giữa các Cõi giới từ Phán xét, fixture hỏng cho contentlint (thẻ cảnh ngoài bộ từ vựng), chính tả tiếng Việt của nội dung (dấu kiểu mới, không chen tên chỉ số tiếng Anh, không "hiếp")
//
// Black-box probe for phase 4b-1 (Underworld – Six Paths in full). It reads the committed content/
// tree through the public content.Load API and generically as YAML (for the card fields status /
// scene / sensitive, whose exact placement is not assumed: a card may carry them itself or inherit
// them from an enclosing item), and runs the contentlint command on the tree and on a mutated copy.
// Realm and Role ids are not assumed: they are recognized by English or Vietnamese keywords in their
// id or name, and the Cosmology is the one the Buddhist Faith is judged by.
package underworldprobe_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"

	"cestlavie/server/content"
	"gopkg.in/yaml.v3"
)

const root = "../.."

var contentDir = filepath.Join(root, "content")

var uwFaiths = []string{"buddhist", "folk"}

func load(t *testing.T) *content.Bundle {
	t.Helper()
	c, err := content.Load(os.DirFS(contentDir))
	if err != nil {
		t.Fatalf("content must load: %v", err)
	}
	return c
}

func cosmology(t *testing.T, c *content.Bundle) string {
	t.Helper()
	j := c.Afterlife.JudgmentFor("buddhist")
	if j == nil {
		t.Fatal("no Judgment for the Buddhist Faith")
	}
	return j.Cosmology
}

// ---------- contentlint ----------

var (
	lintOnce sync.Once
	lintBin  string
	lintErr  error
)

func lint(t *testing.T, dir string) (string, error) {
	t.Helper()
	lintOnce.Do(func() {
		tmp, err := os.MkdirTemp("", "underworldprobe")
		if err != nil {
			lintErr = err
			return
		}
		lintBin = filepath.Join(tmp, "contentlint")
		if runtime.GOOS == "windows" {
			lintBin += ".exe"
		}
		cmd := exec.Command("go", "build", "-o", lintBin, "./contentlint")
		cmd.Dir = ".."
		if out, err := cmd.CombinedOutput(); err != nil {
			lintErr = fmt.Errorf("build contentlint: %v\n%s", err, out)
		}
	})
	if lintErr != nil {
		t.Fatal(lintErr)
	}
	out, err := exec.Command(lintBin, dir).CombinedOutput()
	return string(out), err
}

// ---------- generic YAML ----------

type yfile struct {
	rel  string
	path string
	doc  *yaml.Node
}

func loadTree(t *testing.T, dir string) []*yfile {
	t.Helper()
	var files []*yfile
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "world" || rel == "schema" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".yml") && !strings.HasSuffix(rel, ".yaml") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if len(doc.Content) > 0 {
			files = append(files, &yfile{rel: rel, path: p, doc: &doc})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return files
}

func get(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func str(m *yaml.Node, key string) string {
	if n := get(m, key); n != nil && n.Kind == yaml.ScalarNode {
		return n.Value
	}
	return ""
}

func strs(n *yaml.Node) []string {
	var out []string
	if n == nil {
		return nil
	}
	switch n.Kind {
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				out = append(out, c.Value)
			}
		}
	case yaml.ScalarNode:
		if n.Value != "" {
			out = append(out, n.Value)
		}
	}
	return out
}

// allText joins every scalar under n (keys excluded).
func allText(n *yaml.Node) string {
	var b strings.Builder
	var rec func(*yaml.Node)
	rec = func(n *yaml.Node) {
		switch n.Kind {
		case yaml.MappingNode:
			for i := 1; i < len(n.Content); i += 2 {
				rec(n.Content[i])
			}
		case yaml.SequenceNode, yaml.DocumentNode:
			for _, c := range n.Content {
				rec(c)
			}
		case yaml.ScalarNode:
			b.WriteString(n.Value)
			b.WriteString(" ")
		}
	}
	rec(n)
	return b.String()
}

// card is one playable Afterlife card of the Cosmology: an Afterlife event, a quest step or a crossing.
type card struct {
	kind  string // event | step | crossing
	id    string
	file  *yfile
	node  *yaml.Node
	chain []*yaml.Node // enclosing mapping nodes, outermost first, the card's own node last
}

func (c card) name() string { return c.file.rel + ":" + c.kind + ":" + c.id }

// inherited returns the value of key on the card or the nearest enclosing item that has it.
func (c card) inherited(key string) *yaml.Node {
	for i := len(c.chain) - 1; i >= 0; i-- {
		if n := get(c.chain[i], key); n != nil {
			return n
		}
	}
	return nil
}

// cardsOf finds the Afterlife cards of Cosmology cosmo anywhere in the tree.
func cardsOf(files []*yfile, cosmo string, realms map[string]bool, roleIDs map[string]bool) []card {
	var out []card
	for _, f := range files {
		var rec func(n *yaml.Node, chain []*yaml.Node, key string, role string)
		rec = func(n *yaml.Node, chain []*yaml.Node, key, role string) {
			switch n.Kind {
			case yaml.DocumentNode:
				for _, c := range n.Content {
					rec(c, chain, key, role)
				}
			case yaml.SequenceNode:
				for _, c := range n.Content {
					rec(c, chain, key, role)
				}
			case yaml.MappingNode:
				ch := append(append([]*yaml.Node{}, chain...), n)
				if id := str(n, "id"); id != "" && str(n, "cosmology") == cosmo && roleIDs[id] {
					role = id
				}
				id := str(n, "id")
				switch {
				case get(n, "realms") != nil && (get(n, "choices") != nil || get(n, "outcomes") != nil):
					for _, r := range strs(get(n, "realms")) {
						if realms[r] {
							out = append(out, card{kind: "event", id: id, file: f, node: n, chain: ch})
							break
						}
					}
				case role != "" && key == "steps" && id != "":
					out = append(out, card{kind: "step", id: role + "/" + id, file: f, node: n, chain: ch})
				case role != "" && key == "crossings" && id != "":
					out = append(out, card{kind: "crossing", id: role + "/" + id, file: f, node: n, chain: ch})
				}
				for i := 0; i+1 < len(n.Content); i += 2 {
					rec(n.Content[i+1], ch, n.Content[i].Value, role)
				}
			}
		}
		rec(f.doc, nil, "", "")
	}
	return out
}

// ---------- the probe ----------

var realmKinds = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"ten_courts", regexp.MustCompile(`(?i)court|yama|thập điện|diêm|âm ty|minh phủ|âm phủ|địa phủ`)},
	{"hell", regexp.MustCompile(`(?i)hell|naraka|địa ngục|ngục`)},
	{"hungry_ghost", regexp.MustCompile(`(?i)hungry|preta|ngạ quỷ|quỷ đói`)},
	{"asura", regexp.MustCompile(`(?i)asura|a-?tu-?la|tu la`)},
	{"animal", regexp.MustCompile(`(?i)animal|beast|súc sinh|bàng sinh|loài vật|kiếp thú`)},
	{"heaven", regexp.MustCompile(`(?i)heaven|jade|celestial|thiên đình|thiên giới|thiên cung|cõi trời|ngọc hoàng`)},
	{"ancestors", regexp.MustCompile(`(?i)ancestor|pitr|tổ tiên|tiên tổ|ông bà`)},
	{"pure_land", regexp.MustCompile(`(?i)pure.?land|sukhavati|tịnh độ|cực lạc|niết bàn|nirvana`)},
}

// A ladder is matched bottom → top on rank id + name; the last pattern must match the top rank.
var ladders = []struct {
	name  string
	steps []*regexp.Regexp
}{
	{"underworld", []*regexp.Regexp{
		regexp.MustCompile(`(?i)wander|ghost|spirit|cô hồn|hồn ma|vong hồn|lang thang|ngạ quỷ|vất vưởng|du hồn`),
		regexp.MustCompile(`(?i)demon|guard|ox|horse|ngưu đầu|mã diện|quỷ sứ|quỷ tốt|quỷ canh|lính`),
		regexp.MustCompile(`(?i)collector|impermanence|vô thường|câu hồn|bắt hồn|âm sai|hắc bạch`),
		regexp.MustCompile(`(?i)judge|phán quan`),
		regexp.MustCompile(`(?i)king|court|vương|điện chủ|diêm`),
		regexp.MustCompile(`(?i)tenth|thập điện|chuyển luân|điện thứ mười|thứ mười`),
	}},
	{"folk_deities", []*regexp.Regexp{
		regexp.MustCompile(`(?i)earth|thổ địa|thổ công|ông địa`),
		regexp.MustCompile(`(?i)tutelary|village|thành hoàng|thần làng|thần hoàng`),
		regexp.MustCompile(`(?i)mountain|river|sơn thần|thủy thần|hà bá|thần núi|thần sông`),
		regexp.MustCompile(`(?i)official|heavenly|thiên quan|quan|thiên đình|thiên tào`),
		regexp.MustCompile(`(?i)jade|ngọc hoàng`),
	}},
	{"heavenly_court", []*regexp.Regexp{
		regexp.MustCompile(`(?i)soldier|thiên binh|binh`),
		regexp.MustCompile(`(?i)general|thiên tướng|tướng`),
		regexp.MustCompile(`(?i)immortal|tiên quan|thiên quan|tiên`),
	}},
}

// climbs reports whether the ranks contain the ladder's steps in order, the last one at the top.
func climbs(ranks []content.Rank, steps []*regexp.Regexp) bool {
	if len(ranks) < len(steps) {
		return false
	}
	top := ranks[len(ranks)-1]
	if !steps[len(steps)-1].MatchString(top.ID + " " + top.Name) {
		return false
	}
	i := 0
	for _, re := range steps[:len(steps)-1] {
		for i < len(ranks)-1 && !re.MatchString(ranks[i].ID+" "+ranks[i].Name) {
			i++
		}
		if i >= len(ranks)-1 {
			return false
		}
		i++
	}
	return true
}

func TestUnderworldContent(t *testing.T) {
	c := load(t)
	cosmo := cosmology(t, c)
	var realms []*content.Realm
	realmSet := map[string]bool{}
	for _, r := range c.Afterlife.Realms {
		if r.Cosmology == cosmo {
			realms = append(realms, r)
			realmSet[r.ID] = true
		}
	}
	var roles []*content.Role
	roleSet := map[string]bool{}
	for _, r := range c.Afterlife.Roles {
		if r.Cosmology == cosmo {
			roles = append(roles, r)
			roleSet[r.ID] = true
		}
	}
	files := loadTree(t, contentDir)
	var afterFiles []*yfile
	everything := ""
	for _, f := range files {
		everything += allText(f.doc)
		if strings.HasPrefix(f.rel, "afterlife/") {
			afterFiles = append(afterFiles, f)
		}
	}

	t.Run("realms", func(t *testing.T) {
		used := map[string]bool{}
		for _, k := range realmKinds {
			found := false
			for _, r := range realms {
				if !used[r.ID] && k.re.MatchString(r.ID+" "+r.Name) {
					used[r.ID], found = true, true
					break
				}
			}
			if !found {
				t.Errorf("no %s Realm in Cosmology %q", k.kind, cosmo)
			}
		}
	})

	t.Run("places_and_characters", func(t *testing.T) {
		for _, w := range []struct{ what, re string }{
			{"Homeward Terrace", `(?i)vọng hương`},
			{"City of the Wrongly Dead", `(?i)uổng tử|thành.{0,6}oan`},
			{"Naihe Bridge", `(?i)nại hà`},
			{"Meng Po", `(?i)mạnh bà`},
			{"Ksitigarbha", `(?i)địa tạng`},
			{"18 levels of Hell", `(?i)(18|mười tám) tầng`},
		} {
			if !regexp.MustCompile(w.re).MatchString(everything) {
				t.Errorf("%s does not appear in the content", w.what)
			}
		}
	})

	t.Run("judgment_rules_per_faith", func(t *testing.T) {
		for _, faith := range uwFaiths {
			j := c.Afterlife.JudgmentFor(faith)
			if j == nil || j.Cosmology != cosmo {
				t.Errorf("Faith %q is not judged into Cosmology %q", faith, cosmo)
				continue
			}
			targets := map[string]bool{}
			for _, r := range j.Rules {
				targets[r.Realm] = true
			}
			if len(targets) < 4 {
				t.Errorf("Judgment of Faith %q sends Souls to only %d Realms", faith, len(targets))
			}
		}
	})

	t.Run("realms_reachable_from_judgment", func(t *testing.T) {
		reach := map[string]bool{}
		for _, faith := range uwFaiths {
			if j := c.Afterlife.JudgmentFor(faith); j != nil {
				for _, r := range j.Rules {
					reach[r.Realm] = true
				}
			}
		}
		edges := map[string][]string{}
		for _, r := range realms { // the Sentences and Offers of a Realm (ADR 0022)
			for _, m := range r.Moves {
				edges[r.ID] = append(edges[r.ID], m.To)
			}
		}
		for _, ro := range roles { // a rank's errand Offers
			for _, rk := range ro.Ranks {
				for _, m := range rk.Offers {
					edges[ro.Realm] = append(edges[ro.Realm], m.To)
				}
			}
		}
		for changed := true; changed; {
			changed = false
			for from := range reach {
				for _, to := range edges[from] {
					if !reach[to] {
						reach[to], changed = true, true
					}
				}
			}
		}
		for _, r := range realms {
			if !reach[r.ID] {
				t.Errorf("Realm %q (%s) cannot be reached from Judgment", r.ID, r.Name)
			}
		}
	})

	for _, l := range ladders {
		t.Run("role_ladder_"+l.name, func(t *testing.T) {
			var tried []string
			for _, r := range roles {
				if climbs(r.Ranks, l.steps) {
					if len(r.Quests) == 0 {
						t.Errorf("Role %q has no quest line", r.ID)
					}
					if len(r.Crossings) == 0 {
						t.Errorf("Role %q has no mortal-world crossing", r.ID)
					}
					used := false
					for _, q := range r.Quests {
						for _, s := range q.Steps {
							used = used || s.Crossing != ""
						}
					}
					if !used {
						t.Errorf("no quest of Role %q leads into a mortal crossing", r.ID)
					}
					return
				}
				var names []string
				for _, rk := range r.Ranks {
					names = append(names, rk.Name)
				}
				tried = append(tried, r.ID+":"+strings.Join(names, "→"))
			}
			t.Errorf("no Role of Cosmology %q climbs the %s ladder (Roles: %v)", cosmo, l.name, tried)
		})
	}

	cards := cardsOf(files, cosmo, realmSet, roleSet)

	t.Run("card_count", func(t *testing.T) {
		n := map[string]int{}
		for _, cd := range cards {
			n[cd.kind]++
		}
		t.Logf("Afterlife cards of %q: %d (%v)", cosmo, len(cards), n)
		if len(cards) < 160 {
			t.Errorf("only %d Afterlife cards (events, quest steps, crossings) in Cosmology %q; target about 200", len(cards), cosmo)
		}
		perRealm := map[string]int{}
		for _, cd := range cards {
			if cd.kind == "event" {
				for _, r := range strs(get(cd.node, "realms")) {
					perRealm[r]++
				}
			}
		}
		for _, r := range realms {
			if perRealm[r.ID] < 3 {
				t.Errorf("Realm %q has only %d event cards of its own", r.ID, perRealm[r.ID])
			}
		}
	})

	// Cards are written as draft; the AI pass and human review may move them on (checked, reviewed).
	t.Run("cards_draft", func(t *testing.T) {
		var bad []string
		for _, cd := range cards {
			if s := cd.inherited("status"); s == nil || (s.Value != "draft" && s.Value != "checked" && s.Value != "reviewed") {
				bad = append(bad, cd.name())
			}
		}
		if len(bad) > 0 {
			t.Errorf("%d of %d cards are not status: draft, e.g. %v", len(bad), len(cards), bad[:min(8, len(bad))])
		}
	})

	t.Run("cards_scene_tags", func(t *testing.T) {
		var bad []string
		for _, cd := range cards {
			if len(strs(cd.inherited("scene"))) == 0 {
				bad = append(bad, cd.name())
			}
		}
		if len(bad) > 0 {
			t.Errorf("%d of %d cards have no scene tags, e.g. %v", len(bad), len(cards), bad[:min(8, len(bad))])
		}
	})

	t.Run("cards_sensitive", func(t *testing.T) {
		religion := regexp.MustCompile(`(?i)địa tạng|bồ tát|đức phật|phật tổ|thích ca|quan âm|ngọc hoàng|shiva|vishnu|brahma|ksitigarbha`)
		child := regexp.MustCompile(`(?i)trẻ em|đứa trẻ|đứa bé|em bé|con nít|trẻ con|đứa nhỏ|hài nhi|trẻ nhỏ`)
		var bad []string
		for _, cd := range cards {
			txt := allText(cd.node)
			if !religion.MatchString(txt) && !child.MatchString(txt) {
				continue
			}
			if s := cd.inherited("sensitive"); s == nil || s.Value != "true" {
				bad = append(bad, cd.name())
			}
		}
		if len(bad) > 0 {
			t.Errorf("%d cards touch religious figures or children without sensitive: true, e.g. %v", len(bad), bad[:min(8, len(bad))])
		}
	})

	t.Run("contentlint_passes", func(t *testing.T) {
		if out, err := lint(t, contentDir); err != nil {
			t.Errorf("contentlint fails on the committed content: %v\n%s", err, out)
		}
	})

	t.Run("contentlint_rejects_unknown_scene_tag", func(t *testing.T) {
		var target *card
		for i := range cards {
			if n := get(cards[i].node, "scene"); n != nil && n.Kind == yaml.SequenceNode && len(n.Content) > 0 {
				target = &cards[i]
				break
			}
		}
		if target == nil {
			t.Fatal("no card carries its own scene tags to mutate")
		}
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(contentDir)); err != nil {
			t.Fatal(err)
		}
		get(target.node, "scene").Content[0].Value = "zzprobe_not_a_scene"
		raw, err := yaml.Marshal(target.file.doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(target.file.rel)), raw, 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := lint(t, dir)
		if err == nil {
			t.Errorf("contentlint accepts the unknown scene tag on %s", target.name())
		} else if !strings.Contains(out, "zzprobe_not_a_scene") && !strings.Contains(strings.ToLower(out), "scene") {
			t.Errorf("contentlint fails without naming the bad scene tag:\n%s", out)
		}
	})

	t.Run("vietnamese_spelling", func(t *testing.T) {
		// Old style puts the tone on the second vowel of a word-final oa/oe/uy (hoà, khoẻ, thuỷ); "qu" is a consonant (quỷ is right).
		oldEnd := []string{"oà", "oá", "oả", "oã", "oạ", "oè", "oé", "oẻ", "oẽ", "oẹ", "uỳ", "uý", "uỷ", "uỹ", "uỵ"}
		english := regexp.MustCompile(`\b(Heat|Legacy|Merit|Essence|Memory|Depth|Devotion|Renown|Wealth|Karma|Soul|Realm)\b`)
		var bad []string
		check := func(where, s string) {
			for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) }) {
				if strings.HasPrefix(w, "qu") {
					continue
				}
				for _, e := range oldEnd {
					if strings.HasSuffix(w, e) {
						bad = append(bad, where+": old tone-mark style in "+fmt.Sprintf("%q", w))
					}
				}
			}
			if m := english.FindString(s); m != "" {
				bad = append(bad, where+": English word "+m)
			}
			low := strings.ToLower(s)
			for i := strings.Index(low, "hiếp"); i >= 0; {
				r, _ := utf8.DecodeLastRuneInString(low[:i])
				inWord := i > 0 && unicode.IsLetter(r) // part of another word: thiếp (card, to doze off)
				if !inWord && !strings.HasSuffix(strings.TrimRightFunc(low[:i], unicode.IsSpace), "uy") {
					bad = append(bad, where+": \"hiếp\"")
					break
				}
				j := strings.Index(low[i+1:], "hiếp")
				if j < 0 {
					break
				}
				i += 1 + j
			}
		}
		textKey := regexp.MustCompile(`^(title|text|label|name|why|.*_text|text_.*)$`)
		var rec func(f *yfile, n *yaml.Node, key string)
		rec = func(f *yfile, n *yaml.Node, key string) {
			switch n.Kind {
			case yaml.DocumentNode, yaml.SequenceNode:
				for _, c := range n.Content {
					rec(f, c, key)
				}
			case yaml.MappingNode:
				for i := 0; i+1 < len(n.Content); i += 2 {
					rec(f, n.Content[i+1], n.Content[i].Value)
				}
			case yaml.ScalarNode:
				if textKey.MatchString(key) {
					check(fmt.Sprintf("%s:%d", f.rel, n.Line), n.Value)
				}
			}
		}
		for _, f := range afterFiles {
			rec(f, f.doc, "")
		}
		for _, cd := range cards {
			if cd.kind == "event" {
				rec(cd.file, cd.node, "")
			}
		}
		if len(bad) > 0 {
			t.Errorf("%d spelling problems in player-facing text, e.g. %v", len(bad), bad[:min(10, len(bad))])
		}
	})
}
