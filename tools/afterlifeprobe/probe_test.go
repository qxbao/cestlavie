// Loại đầu vào: nội dung Hậu kiếp mẫu đã commit (Vũ trụ quan, Cõi giới, Hướng đi của Cõi giới, cư dân/phe phái, chỉ số ký ức tiền kiếp), luật Phán xét theo Tôn giáo trên nhật ký Hành vi + Sùng đạo, Tôn giáo "none" lúc sinh → tín ngưỡng dân gian, Sùng đạo tăng nhờ Hướng đi/nghi lễ, thẻ Cải đạo và thẻ chọn vô thần có xác nhận, lựa chọn Cửa luân hồi có giá và khoảng năm/Lãnh thổ (9 Territory thật), Dấu ấn (thời hạn 1–3 Kiếp, âm, hỗn hợp, đủ để có Dấu ấn thứ tư), fixture hỏng cho contentlint (tham chiếu Cõi giới hỏng, biểu thức Phán xét sai cú pháp, thời hạn Dấu ấn ngoài 1–3, Lãnh thổ không tồn tại trong lựa chọn tái sinh, Hướng đi Cõi giới tăng chỉ số lạ), tệp golden phát lại chuỗi Kiếp → Hậu kiếp → Kiếp, API proto + mã sinh, nhãn giao diện tiếng Việt, chính tả tiếng Việt của nội dung (dấu kiểu mới, không chen tiếng Anh, không "hiếp")
//
// Black-box probe for phase 4a (Afterlife engine). It only uses public entry points and
// written files: the committed content/ tree (read generically as YAML: entities are found by
// the GLOSSARY terms in keys or file paths, never by an assumed schema), the contentlint
// command run on mutated copies of that tree, the golden replay file the engine test writes,
// the proto API with its generated code, and the web sources. It does not call engine
// functions: the Afterlife API's names are not specified, and guessing them would turn a
// missing guess into a compile error rather than a behavior check.
package afterlifeprobe_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode"

	"github.com/expr-lang/expr"
	"gopkg.in/yaml.v3"
)

const root = "../.."

var contentDir = filepath.Join(root, "content")

// ---------- contentlint ----------

var (
	lintOnce sync.Once
	lintBin  string
	lintErr  error
)

func buildLint(t *testing.T) string {
	t.Helper()
	lintOnce.Do(func() {
		dir, err := os.MkdirTemp("", "afterlifeprobe")
		if err != nil {
			lintErr = err
			return
		}
		lintBin = filepath.Join(dir, "contentlint")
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
	return lintBin
}

func lint(t *testing.T, dir string) (string, error) {
	t.Helper()
	out, err := exec.Command(buildLint(t), dir).CombinedOutput()
	return string(out), err
}

// ---------- generic YAML model ----------

type yfile struct {
	rel  string // slash path relative to the content dir, lower-case
	path string // absolute path on disk
	doc  *yaml.Node
}

// loadTree parses every YAML file of a content dir except the generated world tables and schemas.
func loadTree(t *testing.T, dir string) []*yfile {
	t.Helper()
	var files []*yfile
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = strings.ToLower(filepath.ToSlash(rel))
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
		if len(doc.Content) == 0 {
			return nil
		}
		files = append(files, &yfile{rel: rel, path: p, doc: &doc})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	return files
}

func norm(k string) string {
	return strings.NewReplacer("_", "", "-", "", " ", "").Replace(strings.ToLower(k))
}

// scalar is one scalar value with the chain of keys above it (file path parts first).
type scalar struct {
	file *yfile
	path []string // normalized: file path parts, then map keys ("" for sequence items)
	key  string   // nearest map key above the value (normalized)
	node *yaml.Node
}

func (s scalar) joined() string { return strings.Join(s.path, "/") }

func walk(f *yfile, n *yaml.Node, path []string, key string, emit func(scalar)) {
	switch n.Kind {
	case yaml.DocumentNode:
		for _, c := range n.Content {
			walk(f, c, path, key, emit)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := norm(n.Content[i].Value)
			walk(f, n.Content[i+1], append(append([]string{}, path...), k), k, emit)
		}
	case yaml.SequenceNode:
		for _, c := range n.Content {
			walk(f, c, path, key, emit)
		}
	case yaml.ScalarNode:
		emit(scalar{file: f, path: path, key: key, node: n})
	case yaml.AliasNode:
		walk(f, n.Alias, path, key, emit)
	}
}

func filePath(f *yfile) []string {
	parts := strings.Split(strings.TrimSuffix(strings.TrimSuffix(f.rel, ".yml"), ".yaml"), "/")
	for i := range parts {
		parts[i] = norm(parts[i])
	}
	return parts
}

func scalars(files []*yfile) []scalar {
	var out []scalar
	for _, f := range files {
		walk(f, f.doc, filePath(f), "", func(s scalar) { out = append(out, s) })
	}
	return out
}

func mapGet(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if norm(m.Content[i].Value) == norm(key) {
			return m.Content[i+1]
		}
	}
	return nil
}

// entity is a mapping node that stands for one item of some kind (a Realm, an Imprint…).
type entity struct {
	file *yfile
	id   string
	path []string // normalized file path parts and keys down to the container
	node *yaml.Node
}

func (e entity) joined() string { return strings.Join(e.path, "/") }

// itemsOf returns the mapping items held by a container: a sequence of maps, a map of maps
// (keyed by id), or a single map with an id.
func itemsOf(f *yfile, n *yaml.Node, path []string) []entity {
	var out []entity
	switch n.Kind {
	case yaml.SequenceNode:
		for _, c := range n.Content {
			if c.Kind == yaml.MappingNode {
				id := ""
				if v := mapGet(c, "id"); v != nil {
					id = v.Value
				}
				out = append(out, entity{file: f, id: id, path: path, node: c})
			}
		}
	case yaml.MappingNode:
		if v := mapGet(n, "id"); v != nil && v.Kind == yaml.ScalarNode {
			return []entity{{file: f, id: v.Value, path: path, node: n}}
		}
		allMaps := len(n.Content) > 0
		for i := 1; i < len(n.Content); i += 2 {
			if n.Content[i].Kind != yaml.MappingNode {
				allMaps = false
			}
		}
		if allMaps {
			for i := 0; i+1 < len(n.Content); i += 2 {
				out = append(out, entity{file: f, id: n.Content[i].Value, path: path, node: n.Content[i+1]})
			}
		}
	}
	return out
}

// entities finds items whose container key matches keyRe, or the top-level items of a file
// whose path matches fileRe (and does not match fileNot).
func entities(files []*yfile, keyRe, fileRe, fileNot *regexp.Regexp) []entity {
	var out []entity
	var rec func(f *yfile, n *yaml.Node, path []string)
	rec = func(f *yfile, n *yaml.Node, path []string) {
		switch n.Kind {
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				k := norm(n.Content[i].Value)
				p := append(append([]string{}, path...), k)
				if keyRe.MatchString(k) {
					out = append(out, itemsOf(f, n.Content[i+1], p)...)
				}
				rec(f, n.Content[i+1], p)
			}
		case yaml.SequenceNode:
			for _, c := range n.Content {
				rec(f, c, path)
			}
		}
	}
	for _, f := range files {
		root := f.doc.Content[0]
		fp := filePath(f)
		if fileRe != nil && fileRe.MatchString(f.rel) && (fileNot == nil || !fileNot.MatchString(f.rel)) {
			out = append(out, itemsOf(f, root, fp)...)
		}
		rec(f, root, fp)
	}
	// One node may be reached both ways: keep the first.
	seen := map[*yaml.Node]bool{}
	uniq := out[:0]
	for _, e := range out {
		if !seen[e.node] {
			seen[e.node] = true
			uniq = append(uniq, e)
		}
	}
	return uniq
}

func entityScalars(e entity) []scalar {
	var out []scalar
	walk(e.file, e.node, e.path, "", func(s scalar) { out = append(out, s) })
	return out
}

func isInt(n *yaml.Node) (int, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag != "!!int" {
		return 0, false
	}
	v, err := strconv.Atoi(n.Value)
	return v, err == nil
}

// ---------- domain finders (GLOSSARY terms) ----------

var afterlifePath = regexp.MustCompile(`realm|cosmolog|afterlife|underworld|heaven|hell|judg|gate|rebirth|imprint`)

func cosmologies(files []*yfile) []entity {
	return entities(files, regexp.MustCompile(`^cosmolog(y|ies)$`), regexp.MustCompile(`cosmolog`),
		regexp.MustCompile(`pursuit|realm|judg|gate|imprint`))
}

func realms(files []*yfile) []entity {
	var out []entity
	for _, e := range entities(files, regexp.MustCompile(`^realms?$`), regexp.MustCompile(`realm`),
		regexp.MustCompile(`pursuit|judg|gate|imprint|option`)) {
		if e.id != "" {
			out = append(out, e)
		}
	}
	return out
}

// realmPursuits are Pursuit items that live in Afterlife data, or Pursuits bound to a Realm/Cosmology.
func realmPursuits(files []*yfile) []entity {
	var out []entity
	for _, e := range entities(files, regexp.MustCompile(`pursuits?$`), regexp.MustCompile(`pursuit`), nil) {
		if e.id == "" {
			continue
		}
		bound := afterlifePath.MatchString(e.joined())
		if !bound {
			for _, s := range entityScalars(e) {
				if regexp.MustCompile(`realm|cosmolog|afterlife`).MatchString(s.key) {
					bound = true
					break
				}
			}
		}
		if bound {
			out = append(out, e)
		}
	}
	return out
}

func judgmentScalars(files []*yfile) []scalar {
	var out []scalar
	for _, s := range scalars(files) {
		if strings.Contains(s.joined(), "judg") {
			out = append(out, s)
		}
	}
	return out
}

func gateOptions(files []*yfile) []entity {
	var out []entity
	for _, e := range entities(files, regexp.MustCompile(`options?$`), regexp.MustCompile(`option`), nil) {
		if regexp.MustCompile(`gate|rebirth|reborn`).MatchString(e.joined()) {
			out = append(out, e)
		}
	}
	return out
}

func imprints(files []*yfile) []entity {
	return entities(files, regexp.MustCompile(`^imprints?$`), regexp.MustCompile(`imprint`), nil)
}

var durationKey = regexp.MustCompile(`lives|duration|last|span|fade|length`)

// harmKey names the lasting effects whose positive value hurts the Life.
var harmKey = regexp.MustCompile(`^(mortality|heat)$`)

func territories(t *testing.T) map[string]bool {
	t.Helper()
	ids := map[string]bool{}
	m, _ := filepath.Glob(filepath.Join(contentDir, "world", "*.yml"))
	re := regexp.MustCompile(`(?m)^territory:\s*(\S+)`)
	for _, p := range m {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if g := re.FindSubmatch(raw); g != nil {
			ids[string(g[1])] = true
		}
	}
	if len(ids) != 12 {
		t.Fatalf("expected the 12 real Territories in content/world, found %d", len(ids))
	}
	return ids
}

func deedKinds(t *testing.T, files []*yfile) []string {
	t.Helper()
	for _, f := range files {
		if f.rel == "life.yml" {
			if d := mapGet(f.doc.Content[0], "deeds"); d != nil {
				var out []string
				for _, c := range d.Content {
					out = append(out, c.Value)
				}
				return out
			}
		}
	}
	t.Fatal("life.yml lists no Deed kinds")
	return nil
}

// ---------- the probe ----------

func TestAfterlifeContentProbe(t *testing.T) {
	files := loadTree(t, contentDir)
	all := scalars(files)

	t.Run("nội dung Hậu kiếp mẫu đã commit", func(t *testing.T) {
		if out, err := lint(t, contentDir); err != nil {
			t.Fatalf("committed content must pass contentlint: %v\n%s", err, out)
		}
		if n := len(cosmologies(files)); n < 1 {
			t.Errorf("no sample Cosmology found in content/ (a 'cosmologies' list or a cosmology file)")
		}
		rs := realms(files)
		if len(rs) < 2 {
			t.Errorf("found %d Realms with an id; the sample Cosmology needs 2–3 to exercise moving between Realms", len(rs))
		}
		rp := realmPursuits(files)
		if len(rp) < 2 {
			t.Errorf("found %d Realm-specific Pursuits; the Afterlife reuses the Pursuit mechanic with Realm Pursuits", len(rp))
		}
		var afterText strings.Builder
		for _, s := range all {
			if afterlifePath.MatchString(s.joined()) {
				afterText.WriteString(strings.ToLower(s.joined() + "=" + s.node.Value + "\n"))
			}
		}
		at := afterText.String()
		if !regexp.MustCompile(`memory|tiền kiếp`).MatchString(at) {
			t.Errorf("Afterlife data has no shared past-life memory stat")
		}
		if !regexp.MustCompile(`faction|inhabitant|figure|role`).MatchString(at) {
			t.Errorf("Afterlife data declares no inhabitants/factions (as Figures)")
		}
	})

	t.Run("luật Phán xét theo Tôn giáo, Sùng đạo và Hành vi", func(t *testing.T) {
		js := judgmentScalars(files)
		if len(js) == 0 {
			t.Fatal("no Judgment rules found in content/ (a 'judgment' key or file)")
		}
		var text strings.Builder
		for _, s := range js {
			text.WriteString(strings.ToLower(s.joined() + "=" + s.node.Value + "\n"))
		}
		jt := text.String()
		if !strings.Contains(jt, "devotion") {
			t.Errorf("Judgment rules never look at Devotion")
		}
		usedDeed := false
		for _, d := range deedKinds(t, files) {
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(d) + `\b`).MatchString(jt) {
				usedDeed = true
			}
		}
		if !usedDeed && !strings.Contains(jt, "deed") {
			t.Errorf("Judgment rules never read the neutral Deed log")
		}
		faiths := []string{"christian", "buddhist", "folk", "hindu", "muslim", "jewish"}
		usedFaith := false
		for _, f := range faiths {
			if strings.Contains(jt, f) {
				usedFaith = true
			}
		}
		if !usedFaith {
			t.Errorf("Judgment rules are not tied to any Faith (%v)", faiths)
		}
		ids := map[string]bool{}
		for _, r := range realms(files) {
			ids[r.id] = true
		}
		target := false
		for _, s := range js {
			if ids[s.node.Value] {
				target = true
			}
		}
		if !target {
			t.Errorf("no Judgment rule names a Realm id as its result")
		}
		compiled := 0
		for _, s := range js {
			v := s.node.Value
			if s.node.Tag == "!!str" && regexp.MustCompile(`[<>=!&|]`).MatchString(v) {
				if _, err := expr.Compile(v); err != nil {
					t.Errorf("Judgment condition %q does not parse as expr-lang: %v", v, err)
				} else {
					compiled++
				}
			}
		}
		if compiled == 0 {
			t.Errorf("Judgment rules hold no declarative expr-lang condition")
		}
	})

	t.Run("Tôn giáo none lúc sinh dẫn tới tín ngưỡng dân gian", func(t *testing.T) {
		found := false
		for _, s := range all {
			if afterlifePath.MatchString(s.joined()) && strings.Contains(strings.ToLower(s.joined()+"="+s.node.Value), "folk") {
				found = true
			}
		}
		if !found {
			t.Errorf("no Afterlife data (Cosmology faiths or Judgment) takes the folk religion, where 'no religion' births must go")
		}
	})

	t.Run("Sùng đạo tăng nhờ Hướng đi tôn giáo và nghi lễ", func(t *testing.T) {
		inPursuit, inEvent := false, false
		for _, s := range all {
			v, ok := isInt(s.node)
			if !ok || v <= 0 || s.key != "devotion" {
				continue
			}
			if strings.Contains(s.joined(), "pursuit") && !afterlifePath.MatchString(s.joined()) {
				inPursuit = true
			}
			if strings.HasPrefix(s.file.rel, "events/") {
				inEvent = true
			}
		}
		if !inPursuit {
			t.Errorf("no Life Pursuit raises Devotion (a positive 'devotion' growth)")
		}
		if !inEvent {
			t.Errorf("no event (rite, religious Deed) raises Devotion (a positive 'devotion' effect)")
		}
	})

	t.Run("thẻ Cải đạo và thẻ chọn vô thần có xác nhận", func(t *testing.T) {
		evs := entities(files, regexp.MustCompile(`^$`), regexp.MustCompile(`^events/`), nil)
		conv, atheist := false, false
		for _, e := range evs {
			var b strings.Builder
			for _, s := range entityScalars(e) {
				b.WriteString(strings.ToLower(s.joined() + "=" + s.node.Value + "\n"))
			}
			txt := strings.ToLower(e.id) + "\n" + b.String()
			if strings.Contains(txt, "conver") {
				conv = true
			}
			if strings.Contains(txt, "atheis") {
				ch := mapGet(e.node, "choices")
				if ch != nil && len(ch.Content) >= 2 {
					atheist = true
				}
			}
		}
		if !conv {
			t.Errorf("no Conversion decision card in content/events")
		}
		if !atheist {
			t.Errorf("no deliberate-atheism decision card (with a way to decline) in content/events")
		}
	})

	t.Run("lựa chọn Cửa luân hồi có giá và khoảng năm/Lãnh thổ", func(t *testing.T) {
		terr := territories(t)
		opts := gateOptions(files)
		if len(opts) < 3 {
			t.Fatalf("found %d Rebirth Gate options; a chosen Gate offers 2–3 and a better Afterlife more/better ones", len(opts))
		}
		for i, o := range opts {
			hasCost := false
			for _, s := range entityScalars(o) {
				if strings.Contains(s.joined(), "cost") {
					hasCost = true
				}
				if strings.Contains(s.key, "territor") {
					if !terr[s.node.Value] {
						t.Errorf("option %d (%s) names Territory %q, not one of the 9 real Territories", i, o.file.rel, s.node.Value)
					}
				}
				if strings.Contains(s.key, "year") || strings.Contains(s.key, "era") {
					if v, ok := isInt(s.node); ok && (v < 1850 || v > 2150) {
						t.Errorf("option %d (%s) has year %d outside the World range 1850–2150", i, o.file.rel, v)
					}
				}
			}
			if !hasCost {
				t.Errorf("Rebirth Gate option %d (%s) states no cost", i, o.file.rel)
			}
		}
	})

	t.Run("Dấu ấn thời hạn 1–3 Kiếp, có loại âm và hỗn hợp", func(t *testing.T) {
		ims := imprints(files)
		if len(ims) < 4 {
			t.Fatalf("found %d Imprints; at least 4 are needed for the drop-one-of-four choice", len(ims))
		}
		durations, negative, mixed := 0, 0, 0
		for _, im := range ims {
			pos, neg := false, false
			for _, s := range entityScalars(im) {
				v, ok := isInt(s.node)
				if !ok {
					continue
				}
				if durationKey.MatchString(s.key) {
					durations++
					if v < 1 || v > 3 {
						t.Errorf("Imprint %q lasts %d Lives; must be 1–3", im.id, v)
					}
					continue
				}
				if harmKey.MatchString(s.key) { // a higher mortality or Heat gain is a burden (ADR 0022)
					v = -v
				}
				if v > 0 {
					pos = true
				}
				if v < 0 {
					neg = true
				}
			}
			switch {
			case neg && pos:
				mixed++
			case neg:
				negative++
			}
		}
		if durations == 0 {
			t.Errorf("no Imprint states how many Lives it lasts")
		}
		if negative == 0 {
			t.Errorf("no purely negative Imprint (the forced Gate needs a heavy negative one)")
		}
		if mixed == 0 {
			t.Errorf("no mixed Imprint (e.g. Scholarship up, Happiness down)")
		}
	})

	t.Run("chính tả tiếng Việt của nội dung", func(t *testing.T) {
		english := regexp.MustCompile(`(?i)\b(heat|legacy|devotion|imprint|realm|judgment|judgement|soul|afterlife|rebirth|gate|faith|wealth|power|renown|karma|pursuit|skill|deed|cosmology|dissolution|abiding|underworld|purgatory|heaven|hell)\b`)
		textKey := regexp.MustCompile(`^(title|text|label|why|name|description|desc|scene|summary|cost)$`)
		for _, s := range all {
			if s.node.Tag != "!!str" || !textKey.MatchString(s.key) {
				continue
			}
			v := s.node.Value
			where := s.file.rel + " " + s.joined()
			// Name records can contain proper names such as Faith from the SSA and ONS.
			isPersonName := s.key == "text" && strings.HasPrefix(s.file.rel, "names/")
			if m := english.FindString(v); m != "" && !isPersonName {
				t.Errorf("%s: English word %q inside Vietnamese text %q", where, m, v)
			}
			for _, w := range strings.FieldsFunc(strings.ToLower(v), func(r rune) bool { return !unicode.IsLetter(r) }) {
				if oldToneMark(w) && !isPersonName { // French names such as Chloé and Zoé keep their own accents
					t.Errorf("%s: old-style tone mark in %q (use the modern style: hòa, khỏe, thủy)", where, w)
				}
				if w == "hiếp" {
					t.Errorf("%s: %q must not appear in game text", where, v)
				}
			}
		}
	})

	// One mutated copy of content/ per new kind of linter error.
	t.Run("fixture hỏng cho contentlint", func(t *testing.T) {
		t.Run("tham chiếu Cõi giới hỏng", func(t *testing.T) {
			t.Parallel()
			mutate(t, "no_such_realm", func(fs []*yfile) (*yfile, bool) {
				ids := map[string]bool{}
				defs := map[*yaml.Node]bool{}
				for _, r := range realms(fs) {
					ids[r.id] = true
					if v := mapGet(r.node, "id"); v != nil {
						defs[v] = true
					}
				}
				var pick *scalar
				for _, s := range scalars(fs) {
					if !ids[s.node.Value] || defs[s.node] || s.key == "id" {
						continue
					}
					if pick == nil || (strings.Contains(s.key, "realm") && !strings.Contains(pick.key, "realm")) {
						c := s
						pick = &c
					}
				}
				if pick == nil {
					return nil, false
				}
				pick.node.Value = "no_such_realm"
				return pick.file, true
			})
		})
		t.Run("biểu thức Phán xét sai cú pháp", func(t *testing.T) {
			t.Parallel()
			mutate(t, "", func(fs []*yfile) (*yfile, bool) {
				for _, s := range judgmentScalars(fs) {
					if s.node.Tag != "!!str" || !regexp.MustCompile(`[<>=!&|]`).MatchString(s.node.Value) {
						continue
					}
					if _, err := expr.Compile(s.node.Value); err == nil {
						s.node.Value = "devotion >= ("
						return s.file, true
					}
				}
				return nil, false
			})
		})
		t.Run("thời hạn Dấu ấn ngoài 1–3", func(t *testing.T) {
			t.Parallel()
			mutate(t, "", func(fs []*yfile) (*yfile, bool) {
				for _, im := range imprints(fs) {
					for _, s := range entityScalars(im) {
						if _, ok := isInt(s.node); ok && durationKey.MatchString(s.key) {
							s.node.Value = "7"
							return s.file, true
						}
					}
				}
				return nil, false
			})
		})
		t.Run("Lãnh thổ không tồn tại trong lựa chọn tái sinh", func(t *testing.T) {
			t.Parallel()
			terr := territories(t)
			mutate(t, "atlantis", func(fs []*yfile) (*yfile, bool) {
				for _, o := range gateOptions(fs) {
					for _, s := range entityScalars(o) {
						if terr[s.node.Value] {
							s.node.Value = "atlantis"
							return s.file, true
						}
					}
				}
				return nil, false
			})
		})
		t.Run("Hướng đi Cõi giới tăng chỉ số lạ", func(t *testing.T) {
			t.Parallel()
			mutate(t, "juggling", func(fs []*yfile) (*yfile, bool) {
				for _, p := range realmPursuits(fs) {
					if m := growthMap(p.node); m != nil {
						m.Content = append(m.Content,
							&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "juggling"},
							&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: "1"})
						m.Style = 0
						return p.file, true
					}
				}
				return nil, false
			})
		})
	})
}

// growthMap returns the first map of stat/Skill deltas inside a Pursuit: a map under a
// stats/skills/growth key whose values are all integers.
func growthMap(n *yaml.Node) *yaml.Node {
	var found *yaml.Node
	var rec func(n *yaml.Node, key string)
	rec = func(n *yaml.Node, key string) {
		if found != nil {
			return
		}
		switch n.Kind {
		case yaml.MappingNode:
			ints := true
			for i := 1; i < len(n.Content); i += 2 {
				if _, ok := isInt(n.Content[i]); !ok {
					ints = false
				}
			}
			if ints && regexp.MustCompile(`stats|skills|growth|effects`).MatchString(key) {
				found = n
				return
			}
			for i := 0; i+1 < len(n.Content); i += 2 {
				rec(n.Content[i+1], norm(n.Content[i].Value))
			}
		case yaml.SequenceNode:
			for _, c := range n.Content {
				rec(c, key)
			}
		}
	}
	rec(n, "")
	return found
}

// mutate copies content/ to a temp dir, checks that rewriting the file to be changed keeps the
// tree clean, applies the change and expects contentlint to fail (mentioning want, if set).
func mutate(t *testing.T, want string, change func([]*yfile) (*yfile, bool)) {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(contentDir)); err != nil {
		t.Fatal(err)
	}
	fs := loadTree(t, dir)
	f, ok := change(fs)
	if !ok {
		t.Fatal("the committed content has nothing of this kind to break (see the content subtests)")
	}
	// Control: the untouched file, rewritten the same way, must still lint clean.
	ctl := t.TempDir()
	if err := os.CopyFS(ctl, os.DirFS(contentDir)); err != nil {
		t.Fatal(err)
	}
	orig := loadTree(t, ctl)
	for _, o := range orig {
		if o.rel == f.rel {
			write(t, o)
		}
	}
	if out, err := lint(t, ctl); err != nil {
		t.Fatalf("control copy (file %s only re-serialized) must lint clean: %v\n%s", f.rel, err, out)
	}
	write(t, f)
	out, err := lint(t, dir)
	if err == nil {
		t.Fatalf("contentlint accepted the broken %s:\n%s", f.rel, out)
	}
	if want != "" && !strings.Contains(out, want) {
		t.Errorf("contentlint failed but does not name %q:\n%s", want, out)
	}
}

func write(t *testing.T, f *yfile) {
	t.Helper()
	raw, err := yaml.Marshal(f.doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

// oldToneMark reports a syllable written in the old tone-mark style (hoà, khoẻ, thuỷ).
func oldToneMark(w string) bool {
	r := []rune(w)
	if len(r) < 2 {
		return false
	}
	a, b := r[len(r)-2], r[len(r)-1]
	if a == 'o' && strings.ContainsRune("àáảãạèéẻẽẹ", b) {
		return true
	}
	if a == 'u' && strings.ContainsRune("ỳýỷỹỵ", b) {
		return !(len(r) >= 3 && r[len(r)-3] == 'q')
	}
	return false
}

// ---------- golden replay, API, web ----------

func TestAfterlifeSurfacesProbe(t *testing.T) {
	t.Run("tệp golden phát lại chuỗi Kiếp → Hậu kiếp → Kiếp", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "server", "internal", "engine", "testdata", "golden.json"))
		if err != nil {
			t.Fatal(err)
		}
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatalf("golden.json must stay JSON: %v", err)
		}
		g := strings.ToLower(string(raw))
		for _, term := range []string{"realm", "judg", "imprint"} {
			if !strings.Contains(g, term) {
				t.Errorf("golden replay never shows %q: it must cover a full Life → Afterlife → Life chain", term)
			}
		}
		if !strings.Contains(g, "gate") && !strings.Contains(g, "rebirth") {
			t.Errorf("golden replay never shows a Rebirth Gate")
		}
		life, err := os.ReadFile(filepath.Join(contentDir, "life.yml"))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`(?m)^birth_text:\s*(.+)$`).FindSubmatch(life)
		if m == nil {
			t.Fatal("life.yml has no birth_text")
		}
		birth := strings.Trim(strings.TrimSpace(string(m[1])), `"'`)
		if n := strings.Count(string(raw), birth); n < 2 {
			t.Errorf("golden replay has %d birth line(s) %q; the chain must reach a second Life", n, birth)
		}
	})

	t.Run("API proto và mã sinh", func(t *testing.T) {
		read := func(glob string) string {
			var b strings.Builder
			m, _ := filepath.Glob(glob)
			for _, p := range m {
				raw, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				b.Write(raw)
			}
			return strings.ToLower(b.String())
		}
		proto := read(filepath.Join(root, "proto", "cestlavie", "v1", "*.proto"))
		web := read(filepath.Join(root, "web", "src", "gen", "cestlavie", "v1", "*.ts"))
		goGen := read(filepath.Join(root, "server", "gen", "cestlavie", "v1", "*.go"))
		for _, term := range []string{"realm", "judgment", "imprint", "devotion"} {
			if !strings.Contains(proto, term) {
				t.Errorf("proto API does not expose %q", term)
			}
			if !strings.Contains(web, term) || !strings.Contains(goGen, term) {
				t.Errorf("generated code is out of date with the proto for %q (run make gen)", term)
			}
		}
		if !strings.Contains(proto, "gate") && !strings.Contains(proto, "rebirth") {
			t.Errorf("proto API does not expose Rebirth Gate options")
		}
	})

	t.Run("nhãn giao diện tiếng Việt", func(t *testing.T) {
		var b strings.Builder
		src := filepath.Join(root, "web", "src")
		err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "gen" {
					return filepath.SkipDir
				}
				return nil
			}
			if (strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".tsx")) && !strings.Contains(p, ".test.") {
				raw, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				b.Write(raw)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		ui := strings.ToLower(b.String())
		for _, label := range []string{"phán xét", "cõi", "luân hồi", "dấu ấn", "sùng đạo"} {
			if !strings.Contains(ui, label) {
				t.Errorf("web client has no Vietnamese label %q (GLOSSARY in-game name)", label)
			}
		}
	})
}
