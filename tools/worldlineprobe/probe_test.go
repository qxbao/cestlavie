// Loại đầu vào: kịch bản tương lai 2025–2075 trong content/ (xác suất, khung năm, Lãnh thổ, bộ điều chỉnh dữ liệu Lãnh thổ–năm), kịch bản có khung năm hỏng (trước 2025, đảo ngược, quá năm cuối), kịch bản chạm Lãnh thổ không tồn tại, kịch bản có bộ điều chỉnh nhắm vào dữ liệu không tồn tại, thẻ mới của phase 5b so với mốc trước phase (trạng thái, thẻ cảnh), chính tả tiếng Việt của thẻ mới (dấu kiểu mới, không chen thuật ngữ tiếng Anh, không "hiếp"), tên chính khách/công ty có thật trong thẻ tương lai, nhãn Đại kiếp (Kalpa) trong web/src và trường Kalpa/kịch bản trong proto
//
// Black-box probe for phase 5b (Future & World Line). It reads the committed content/ tree
// generically as YAML, runs the contentlint command on mutated copies, and reads web/ and proto/
// sources as text. It does not assume file names or ids. A scenario is a YAML mapping that has an
// `id`, a probability (a key containing "prob" or "chance"), a key naming Territories (containing
// "territor"), a year window and modifiers (a key containing "modif"). The year window is a key
// years/window/year_window/year_range/span/period (a two-item list or a from/to, start/end mapping)
// or from/to (start/end) keys on the scenario itself. Cards are found as in the phase 5a probe.
package worldlineprobe_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode"

	"gopkg.in/yaml.v3"
)

const (
	root = "../.."
	// The commit phase 5b started from: cards whose id existed there are not new.
	baseCommit = "b546b75a9f16cb846b504e737da7ef2e8de9b682"
	future     = 2025
)

// ---------- generic YAML ----------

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

// keyLike returns the value of the first key matching re.
func keyLike(m *yaml.Node, re *regexp.Regexp) (string, *yaml.Node) {
	if m == nil || m.Kind != yaml.MappingNode {
		return "", nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if re.MatchString(m.Content[i].Value) {
			return m.Content[i].Value, m.Content[i+1]
		}
	}
	return "", nil
}

var (
	probKey    = regexp.MustCompile(`(?i)prob|chance`)
	terrKey    = regexp.MustCompile(`(?i)territor`)
	modKey     = regexp.MustCompile(`(?i)modif`)
	windowKey  = regexp.MustCompile(`^(years|window|year_window|year_range|span|period)$`)
	dataTarget = regexp.MustCompile(`(?i)mortal|wealth|unrest|fertil|income|birth|literac|gdp|life_?exp|urban|violen|conflict|poverty|death|famine|war`)
)

func isScenario(n *yaml.Node) bool {
	if get(n, "id") == nil {
		return false
	}
	_, p := keyLike(n, probKey)
	_, tr := keyLike(n, terrKey)
	_, m := keyLike(n, modKey)
	return p != nil && tr != nil && m != nil
}

type yfile struct {
	rel, path string
	doc       *yaml.Node
}

func skipDir(rel string) bool {
	for _, p := range []string{"schema", "reviews", "briefs", "moments"} {
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

func loadTree(t *testing.T, dir string) []*yfile {
	t.Helper()
	var files []*yfile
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
		var doc yaml.Node
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		files = append(files, &yfile{rel: rel, path: p, doc: &doc})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

type scen struct {
	file *yfile
	node *yaml.Node
	id   string
}

func findScenarios(files []*yfile) []scen {
	var out []scen
	var walk func(f *yfile, n *yaml.Node)
	walk = func(f *yfile, n *yaml.Node) {
		if n.Kind == yaml.MappingNode && isScenario(n) {
			out = append(out, scen{file: f, node: n, id: get(n, "id").Value})
			return
		}
		for _, c := range n.Content {
			walk(f, c)
		}
	}
	for _, f := range files {
		walk(f, f.doc)
	}
	return out
}

// window returns the year window of a scenario and the scalar nodes holding its two ends.
func window(n *yaml.Node) (from, to *yaml.Node) {
	pair := func(m *yaml.Node) (*yaml.Node, *yaml.Node) {
		for _, k := range [][2]string{{"from", "to"}, {"start", "end"}, {"year_from", "year_to"}, {"from_year", "to_year"}, {"start_year", "end_year"}} {
			if a, b := get(m, k[0]), get(m, k[1]); a != nil && b != nil && a.Kind == yaml.ScalarNode && b.Kind == yaml.ScalarNode {
				return a, b
			}
		}
		return nil, nil
	}
	if _, w := keyLike(n, windowKey); w != nil {
		if w.Kind == yaml.SequenceNode && len(w.Content) == 2 {
			return w.Content[0], w.Content[1]
		}
		if a, b := pair(w); a != nil {
			return a, b
		}
	}
	return pair(n)
}

func territoriesOf(n *yaml.Node) []*yaml.Node {
	_, tr := keyLike(n, terrKey)
	switch {
	case tr == nil:
		return nil
	case tr.Kind == yaml.SequenceNode:
		return tr.Content
	case tr.Kind == yaml.ScalarNode:
		return []*yaml.Node{tr}
	}
	return nil
}

// dataTargetNode finds, in the modifiers of a scenario, the first scalar (key or value) naming a
// field of the Territory–year data.
func dataTargetNode(n *yaml.Node) *yaml.Node {
	_, m := keyLike(n, modKey)
	var found *yaml.Node
	var walk func(x *yaml.Node)
	walk = func(x *yaml.Node) {
		if found != nil || x == nil {
			return
		}
		if x.Kind == yaml.ScalarNode && dataTarget.MatchString(x.Value) {
			found = x
			return
		}
		for _, c := range x.Content {
			walk(c)
		}
	}
	walk(m)
	return found
}

func worldYears(t *testing.T) (int, int, map[string]bool) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, "content", "world", "world.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var w struct {
		From, To    int
		Territories []struct{ ID string }
	}
	if err := yaml.Unmarshal(raw, &w); err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, x := range w.Territories {
		ids[x.ID] = true
	}
	return w.From, w.To, ids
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
		tmp, err := os.MkdirTemp("", "worldlineprobe")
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

// mutated copies content/ to a temp dir, lets mutate change the first scenario found there, writes
// that scenario's file back and returns the directory.
func mutated(t *testing.T, mutate func(t *testing.T, s scen)) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(root, "content"))); err != nil {
		t.Fatal(err)
	}
	ss := findScenarios(loadTree(t, dir))
	if len(ss) == 0 {
		t.Fatal("content/ holds no scenario (a mapping with id, probability, Territories and modifiers)")
	}
	s := ss[0]
	if mutate != nil {
		mutate(t, s)
	}
	out, err := yaml.Marshal(s.file.doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.file.path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func setWindow(a, b int) func(t *testing.T, s scen) {
	return func(t *testing.T, s scen) {
		from, to := window(s.node)
		if from == nil {
			t.Fatalf("scenario %q has no year window I can read", s.id)
		}
		from.Value, to.Value = strconv.Itoa(a), strconv.Itoa(b)
	}
}

func mustReject(t *testing.T, dir, what string) {
	t.Helper()
	out, err := lint(t, dir)
	if err == nil {
		t.Fatalf("contentlint accepts a scenario with %s:\n%s", what, out)
	}
}

// ---------- cards (as in the phase 5a probe) ----------

type card struct {
	file, id, status string
	scene            []string
	texts            []string
}

var textKeys = map[string]bool{
	"title": true, "text": true, "label": true, "why": true, "name": true,
	"figure_text": true, "cost_text": true, "life_text": true, "afterlife_text": true,
}

func sceneOf(n *yaml.Node) []string {
	s := get(n, "scene")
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

func walkCards(n *yaml.Node, file string, topEvent bool, status string, scene []string, out *[]card) {
	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, e := range n.Content {
			walkCards(e, file, topEvent, status, scene, out)
		}
	case yaml.MappingNode:
		own := false
		if s := get(n, "status"); s != nil && s.Kind == yaml.ScalarNode {
			status, own = s.Value, true
		}
		if sc := sceneOf(n); len(sc) > 0 {
			scene = sc
		}
		id := get(n, "id")
		hasText := get(n, "text") != nil || get(n, "title") != nil || get(n, "figure_text") != nil
		if id != nil && hasText && (own || topEvent || status != "") {
			c := card{file: file, id: id.Value, status: status, scene: scene}
			collectTexts(n, &c.texts)
			*out = append(*out, c)
			return
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			walkCards(n.Content[i+1], file, false, status, scene, out)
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
	if topEvent && len(doc.Content) == 1 && doc.Content[0].Kind == yaml.SequenceNode {
		for _, e := range doc.Content[0].Content {
			walkCards(e, rel, true, "", nil, &out)
		}
		return out
	}
	walkCards(&doc, rel, false, "", nil, &out)
	return out
}

func cardSkip(rel string) bool { return skipDir(rel) || strings.HasPrefix(rel, "world/") }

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

// newCards lists the cards that are not in the base commit. Three subtests need it and finding it costs one
// git process per content file, so it is computed once per test binary (the result is read-only).
func newCards(t *testing.T) []card {
	t.Helper()
	newCardsOnce.Do(func() { newCardsList, newCardsSkip = computeNewCards(t) })
	if newCardsSkip != "" {
		t.Skip(newCardsSkip)
	}
	return newCardsList
}

var (
	newCardsOnce sync.Once
	newCardsList []card
	newCardsSkip string
)

func computeNewCards(t *testing.T) (cards []card, skip string) {
	t.Helper()
	finished := false
	defer func() { // git() skips the test through runtime.Goexit; remember that for the later callers
		if !finished {
			skip = "git is unavailable: the base commit is needed to tell new cards apart"
		}
	}()
	base := map[string]bool{}
	for _, f := range strings.Split(strings.TrimSpace(string(git(t, "ls-tree", "-r", "--name-only", baseCommit, "content/"))), "\n") {
		rel := strings.TrimPrefix(f, "content/")
		if !strings.HasSuffix(rel, ".yml") || cardSkip(rel) {
			continue
		}
		for _, c := range parseCards(t, rel, git(t, "show", baseCommit+":"+f)) {
			base[c.id] = true
		}
	}
	dir := filepath.Join(root, "content")
	var out []card
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yml") {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		if cardSkip(rel) {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, c := range parseCards(t, rel, raw) {
			if !base[c.id] {
				out = append(out, c)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	finished = true
	return out, ""
}

var englishTerm = regexp.MustCompile(`(?i)\b(kalpa|world ?line|scenario|chronicle|souls?|legacy|heat|figures?|afterlife|anomal(y|ies)|abiding|buddhahood|imprint|realm|faith|wealth|unrest|mortality)\b`)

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
		return len(r) < 3 || r[len(r)-3] != 'q'
	}
	return false
}

func words(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) })
}

var (
	rape  = regexp.MustCompile(`(?i)(^|[^\p{L}])hiếp`)
	bully = regexp.MustCompile(`(?i)ăn hiếp`)
	// Real living politicians and companies the future scenarios must not name.
	realName = regexp.MustCompile(`(?i)\b(trump|biden|harris|obama|putin|zelensky|xi jinping|tập cận bình|modi|kim jong|netanyahu|macron|starmer|tô lâm|musk|openai|google|alphabet|microsoft|apple|amazon|meta|facebook|tesla|nvidia|tiktok|bytedance|huawei|samsung|vingroup|anthropic)\b`)
)

func anySource(t *testing.T, re *regexp.Regexp, dirs ...string) bool {
	t.Helper()
	found := false
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil || found {
				return err
			}
			if d.IsDir() {
				if n := d.Name(); n == "gen" || n == "node_modules" {
					return filepath.SkipDir
				}
				return nil
			}
			n := d.Name()
			if strings.Contains(n, ".test.") || strings.Contains(n, "_test.") {
				return nil
			}
			switch filepath.Ext(n) {
			case ".ts", ".tsx", ".proto":
			default:
				return nil
			}
			raw, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			found = re.Match(raw)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return found
}

func TestWorldLineContentProbe(t *testing.T) {
	_, to, terrs := worldYears(t)
	ss := findScenarios(loadTree(t, filepath.Join(root, "content")))

	t.Run("kịch bản tương lai 2025–2075 trong content", func(t *testing.T) {
		if len(ss) < 10 || len(ss) > 16 {
			t.Fatalf("want about 12 future scenarios in content/, found %d", len(ss))
		}
		ids := map[string]bool{}
		for _, s := range ss {
			if ids[s.id] {
				t.Errorf("scenario id %q is used twice", s.id)
			}
			ids[s.id] = true
			_, p := keyLike(s.node, probKey)
			if v, err := strconv.ParseFloat(p.Value, 64); err != nil || v <= 0 || v > 1 {
				t.Errorf("scenario %q: probability %q is not in (0, 1]", s.id, p.Value)
			}
			a, b := window(s.node)
			if a == nil {
				t.Errorf("scenario %q has no year window", s.id)
			} else {
				x, _ := strconv.Atoi(a.Value)
				y, _ := strconv.Atoi(b.Value)
				if x < future || y > to || x > y {
					t.Errorf("scenario %q: window %s–%s is not within %d–%d", s.id, a.Value, b.Value, future, to)
				}
			}
			tr := territoriesOf(s.node)
			if len(tr) == 0 {
				t.Errorf("scenario %q touches no Territory", s.id)
			}
			for _, x := range tr {
				if !terrs[x.Value] && x.Value != "all" && x.Value != "*" {
					t.Errorf("scenario %q touches unknown Territory %q", s.id, x.Value)
				}
			}
			if dataTargetNode(s.node) == nil {
				t.Errorf("scenario %q has no modifier on the Territory–year data (mortality, wealth, unrest…)", s.id)
			}
		}
		if out, err := lint(t, filepath.Join(root, "content")); err != nil {
			t.Fatalf("contentlint rejects the committed content:\n%s", out)
		}
	})

	t.Run("bản sao content ghi lại nguyên trạng vẫn hợp lệ", func(t *testing.T) {
		t.Parallel()
		if out, err := lint(t, mutated(t, nil)); err != nil {
			t.Fatalf("test premise: a re-encoded copy of content/ must pass contentlint:\n%s", out)
		}
	})

	for _, c := range []struct {
		name string
		a, b int
	}{
		{"khung năm hỏng: trước 2025", 1990, 2005},
		{"khung năm hỏng: đảo ngược", 2060, 2030},
		{"khung năm hỏng: quá năm cuối", to + 5, to + 20},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			mustReject(t, mutated(t, setWindow(c.a, c.b)), fmt.Sprintf("the year window %d–%d", c.a, c.b))
		})
	}

	t.Run("kịch bản chạm Lãnh thổ không tồn tại", func(t *testing.T) {
		t.Parallel()
		mustReject(t, mutated(t, func(t *testing.T, s scen) {
			tr := territoriesOf(s.node)
			if len(tr) == 0 {
				t.Fatalf("scenario %q names no Territory", s.id)
			}
			tr[0].Value = "atlantis_nowhere"
		}), "an unknown Territory")
	})

	t.Run("bộ điều chỉnh nhắm vào dữ liệu không tồn tại", func(t *testing.T) {
		t.Parallel()
		mustReject(t, mutated(t, func(t *testing.T, s scen) {
			n := dataTargetNode(s.node)
			if n == nil {
				t.Fatalf("scenario %q has no modifier naming Territory–year data", s.id)
			}
			n.Value = "no_such_data"
		}), "a modifier on unknown Territory–year data")
	})

	t.Run("thẻ mới của phase 5b: số lượng, trạng thái, thẻ cảnh", func(t *testing.T) {
		cards := newCards(t)
		if len(cards) < 50 {
			t.Fatalf("phase 5b adds %d new cards; about 60 scenario cards (about 5 per scenario) plus the End scene are expected", len(cards))
		}
		for _, c := range cards {
			if c.status != "draft" && c.status != "checked" && c.status != "reviewed" {
				t.Errorf("%s: new card %q has status %q (want draft)", c.file, c.id, c.status)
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

	t.Run("tên chính khách/công ty có thật trong thẻ tương lai", func(t *testing.T) {
		for _, c := range newCards(t) {
			for _, s := range c.texts {
				if m := realName.FindString(s); m != "" {
					t.Errorf("%s: card %q names a real politician or company %q: %q", c.file, c.id, m, s)
				}
			}
		}
	})

	t.Run("nhãn Đại kiếp (Kalpa) trong web/src và trường Kalpa/kịch bản trong proto", func(t *testing.T) {
		if !anySource(t, regexp.MustCompile(`(?i)đại kiếp`), filepath.Join(root, "web", "src")) {
			t.Error(`the web app never shows the Kalpa of a Soul under its in-game name "Đại kiếp" (GLOSSARY.md)`)
		}
		if !anySource(t, regexp.MustCompile(`(?i)kalpa`), filepath.Join(root, "proto")) {
			t.Error("proto/ carries no Kalpa field: the web cannot show a Soul's Kalpa")
		}
		if !anySource(t, regexp.MustCompile(`(?i)scenario|world_line`), filepath.Join(root, "proto")) {
			t.Error("proto/ carries no scenario / World Line field: the Chronicle cannot list the scenarios a Life lived through")
		}
	})
}
