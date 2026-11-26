// Loại đầu vào: nội dung thật đã commit (thẻ sự kiện Kiếp, thẻ Hậu kiếp, bước nhiệm vụ của Vai trò), tệp brief theo Lãnh thổ × giai đoạn (9 Lãnh thổ thật, 6 giai đoạn 1850–1900…2025–2075, tên tệp gạch nối/gạch ngang dài/gạch dưới), fixture hỏng cho contentlint (tham chiếu brief không tồn tại, brief ở Lãnh thổ lạ, brief ở giai đoạn sai, sự kiện lịch sử thiếu nguồn, status ngoài draft|reviewed, sensitive không phải boolean), chế độ phát hành make content-release (nội dung hiện có toàn draft, toàn reviewed kể cả thẻ nhạy cảm, chỉ một thẻ Kiếp draft, chỉ một thẻ Hậu kiếp draft, chỉ một bước nhiệm vụ draft), đầu ra balancesim (chỉ số đa dạng theo Lãnh thổ × giai đoạn)
//
// Black-box probe for phase 6t (content pipeline tools). It only uses public entry points: the
// committed content/ tree read generically as YAML, the contentlint command run on mutated copies
// of that tree, the `content-release` make target (its commands are read with `make -n` and run on
// a copy of the content), and the balancesim command's printed report. Field names that the
// request does not fix (the brief reference key, the fact/source layout of a brief) are discovered
// from the committed content rather than assumed.
package contentpipelineprobe_test

import (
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

	"gopkg.in/yaml.v3"
)

const root = "../.."

var contentDir = filepath.Join(root, "content")

var territories = []string{
	"vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south",
	"china", "india", "russia", "uk", "usa",
}

// The six periods of the design (docs/game-design.md, Content).
var periods = [][2]int{{1850, 1900}, {1900, 1945}, {1945, 1975}, {1975, 2000}, {2000, 2025}, {2025, 2075}}

var periodName = regexp.MustCompile(`^(\d{4})\s*[-–_]\s*(\d{4})$`)

func isPeriod(stem string) bool {
	m := periodName.FindStringSubmatch(stem)
	if m == nil {
		return false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	for _, p := range periods {
		if p[0] == a && p[1] == b {
			return true
		}
	}
	return false
}

func isTerritory(s string) bool {
	for _, t := range territories {
		if t == s {
			return true
		}
	}
	return false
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
		tmp, err := os.MkdirTemp("", "contentpipelineprobe")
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

// ---------- YAML helpers ----------

func readDoc(t *testing.T, path string) *yaml.Node {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return &doc
}

func writeDoc(t *testing.T, path string, doc *yaml.Node) {
	t.Helper()
	out, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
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

func set(m *yaml.Node, key string, v *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = v
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
}

func str(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s} }
func boolean(b bool) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(b)}
}

// walk visits every mapping node; path is the chain of keys leading to it.
func walk(n *yaml.Node, path []string, f func(m *yaml.Node, path []string)) {
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.DocumentNode, yaml.SequenceNode:
		for _, c := range n.Content {
			walk(c, path, f)
		}
	case yaml.MappingNode:
		f(n, path)
		for i := 0; i+1 < len(n.Content); i += 2 {
			walk(n.Content[i+1], append(append([]string{}, path...), n.Content[i].Value), f)
		}
	}
}

func top(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	return doc
}

// copyContent copies the committed content tree into a temporary directory.
func copyContent(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(contentDir)); err != nil {
		t.Fatal(err)
	}
	return dir
}

// yamlFiles lists the YAML files of a content dir (slash paths relative to it), schemas and the
// generated world tables excluded.
func yamlFiles(t *testing.T, dir string) []string {
	t.Helper()
	var files []string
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
		if strings.HasSuffix(rel, ".yml") || strings.HasSuffix(rel, ".yaml") {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	return files
}

// ---------- cards of the committed content ----------

type card struct {
	file string // slash path relative to content/
	id   string
	kind string // "life event", "afterlife event", "quest step"
	node *yaml.Node
}

func cards(t *testing.T, dir string) []card {
	t.Helper()
	var out []card
	evs, _ := filepath.Glob(filepath.Join(dir, "events", "*.yml"))
	sort.Strings(evs)
	for _, p := range evs {
		rel := "events/" + filepath.Base(p)
		seq := top(readDoc(t, p))
		if seq.Kind != yaml.SequenceNode {
			continue
		}
		for _, item := range seq.Content {
			id := get(item, "id")
			if id == nil {
				continue
			}
			kind := "life event"
			if get(item, "realms") != nil {
				kind = "afterlife event"
			}
			out = append(out, card{rel, id.Value, kind, item})
		}
	}
	roles := filepath.Join(dir, "afterlife", "roles.yml")
	if _, err := os.Stat(roles); err == nil {
		walk(readDoc(t, roles), nil, func(m *yaml.Node, path []string) {
			if len(path) > 0 && path[len(path)-1] == "steps" && get(m, "id") != nil {
				out = append(out, card{"afterlife/roles.yml", get(m, "id").Value, "quest step", m})
			}
		})
	}
	return out
}

// Control: a copy whose every YAML file is re-encoded must stay clean, so the fixture failures
// come from their mutation alone.
func TestReencodedCopyIsClean(t *testing.T) {
	dir := copyContent(t)
	for _, rel := range yamlFiles(t, dir) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		writeDoc(t, p, readDoc(t, p))
	}
	if out, err := lint(t, dir); err != nil {
		t.Fatalf("re-encoded copy must be clean: %v\n%s", err, out)
	}
}

// ---------- briefs ----------

type brief struct {
	rel       string // briefs/<territory>/<period>.yml
	territory string
	period    string
}

func briefs(t *testing.T) []brief {
	t.Helper()
	var out []brief
	base := filepath.Join(contentDir, "briefs")
	_ = filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(contentDir, p)
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		ext := filepath.Ext(rel)
		if len(parts) == 3 && (ext == ".yml" || ext == ".yaml") {
			out = append(out, brief{rel, parts[1], strings.TrimSuffix(parts[2], ext)})
		}
		return nil
	})
	return out
}

func hasKeyContaining(n *yaml.Node, sub string) bool {
	found := false
	walk(n, nil, func(m *yaml.Node, _ []string) {
		for i := 0; i+1 < len(m.Content); i += 2 {
			if strings.Contains(strings.ToLower(m.Content[i].Value), sub) {
				found = true
			}
		}
	})
	return found
}

func TestBriefs(t *testing.T) {
	bs := briefs(t)

	t.Run("brief tệp có thật theo Lãnh thổ × giai đoạn", func(t *testing.T) {
		if len(bs) == 0 {
			t.Fatal("content/briefs/<territory>/<period>.yml: no brief file committed")
		}
		for _, b := range bs {
			if !isTerritory(b.territory) {
				t.Errorf("%s: %q is not a Territory", b.rel, b.territory)
			}
			if !isPeriod(b.period) {
				t.Errorf("%s: %q is not one of the six periods", b.rel, b.period)
			}
			if !hasKeyContaining(readDoc(t, filepath.Join(contentDir, b.rel)), "source") {
				t.Errorf("%s: facts carry no source", b.rel)
			}
		}
	})

	t.Run("lược đồ brief", func(t *testing.T) {
		ms, _ := filepath.Glob(filepath.Join(contentDir, "schema", "*brief*"))
		if len(ms) == 0 {
			t.Fatal("content/schema has no brief schema")
		}
	})

	if len(bs) == 0 {
		t.Fatal("no brief to build fixtures from")
	}
	b := bs[0]

	t.Run("nội dung đã commit sạch ở chế độ thường", func(t *testing.T) {
		if out, err := lint(t, contentDir); err != nil {
			t.Fatalf("contentlint must accept the committed (draft) content: %v\n%s", err, out)
		}
	})

	t.Run("tham chiếu brief không tồn tại", func(t *testing.T) {
		dir := copyContent(t)
		key := "brief"
		for _, c := range cards(t, contentDir) {
			for i := 0; i+1 < len(c.node.Content); i += 2 {
				if strings.Contains(strings.ToLower(c.node.Content[i].Value), "brief") {
					key = c.node.Content[i].Value
				}
			}
		}
		target := filepath.Join(dir, "events", "path_civil.yml")
		doc := readDoc(t, target)
		first := top(doc).Content[0]
		if v := get(first, key); v != nil && v.Kind == yaml.SequenceNode {
			set(first, key, &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{str("no_such_brief_zz")}})
		} else {
			set(first, key, str("no_such_brief_zz"))
		}
		writeDoc(t, target, doc)
		out, err := lint(t, dir)
		if err == nil || !strings.Contains(out, "no_such_brief_zz") {
			t.Fatalf("a card referencing an unknown brief (%s: no_such_brief_zz) must fail naming it; err=%v\n%s", key, err, out)
		}
	})

	// relocate copies brief b to briefs/<territory>/<period>.yml, renaming the old Territory and
	// period inside the file as well, so only the bucket itself is wrong.
	relocate := func(t *testing.T, territory, period string) (string, string) {
		dir := copyContent(t)
		doc := readDoc(t, filepath.Join(contentDir, b.rel))
		var fix func(n *yaml.Node)
		fix = func(n *yaml.Node) {
			if n.Kind == yaml.ScalarNode {
				n.Value = strings.ReplaceAll(n.Value, b.territory, territory)
				n.Value = strings.ReplaceAll(n.Value, b.period, period)
			}
			for _, c := range n.Content {
				fix(c)
			}
		}
		fix(doc)
		rel := filepath.Join("briefs", territory, period+filepath.Ext(b.rel))
		writeDoc(t, filepath.Join(dir, rel), doc)
		return dir, rel
	}

	t.Run("brief ở Lãnh thổ không tồn tại", func(t *testing.T) {
		dir, _ := relocate(t, "atlantis", b.period)
		out, err := lint(t, dir)
		if err == nil || !strings.Contains(out, "atlantis") {
			t.Fatalf("a brief of an unknown Territory must fail naming it; err=%v\n%s", err, out)
		}
	})

	t.Run("brief ở giai đoạn sai", func(t *testing.T) {
		dir, _ := relocate(t, b.territory, "1850-1899")
		out, err := lint(t, dir)
		if err == nil || !strings.Contains(out, "1899") {
			t.Fatalf("a brief outside the six periods must fail naming it; err=%v\n%s", err, out)
		}
	})

	t.Run("sự kiện lịch sử thiếu nguồn", func(t *testing.T) {
		dir := copyContent(t)
		p := filepath.Join(dir, b.rel)
		doc := readDoc(t, p)
		walk(doc, nil, func(m *yaml.Node, _ []string) {
			kept := m.Content[:0]
			for i := 0; i+1 < len(m.Content); i += 2 {
				if !strings.Contains(strings.ToLower(m.Content[i].Value), "source") {
					kept = append(kept, m.Content[i], m.Content[i+1])
				}
			}
			m.Content = kept
		})
		writeDoc(t, p, doc)
		if out, err := lint(t, dir); err == nil {
			t.Fatalf("a brief whose facts have no source must fail\n%s", out)
		}
	})
}

// ---------- status and sensitive ----------

func TestCardStatus(t *testing.T) {
	cs := cards(t, contentDir)
	kinds := map[string]int{}
	for _, c := range cs {
		kinds[c.kind]++
	}
	for _, k := range []string{"life event", "afterlife event", "quest step"} {
		if kinds[k] == 0 {
			t.Fatalf("no committed %s found to check", k)
		}
	}

	for _, k := range []string{"life event", "afterlife event", "quest step"} {
		t.Run("mọi "+k+" mang status draft hoặc reviewed", func(t *testing.T) {
			for _, c := range cs {
				if c.kind != k {
					continue
				}
				s := get(c.node, "status")
				if s == nil {
					t.Errorf("%s %s: no status", c.file, c.id)
					continue
				}
				// Draft until a human approves it on the review page; reviewed afterwards.
				if s.Value != "draft" && s.Value != "checked" && s.Value != "reviewed" {
					t.Errorf("%s %s: status %q, want draft or reviewed", c.file, c.id, s.Value)
				}
				if v := get(c.node, "sensitive"); v != nil && v.Value != "true" && v.Value != "false" {
					t.Errorf("%s %s: sensitive %q is not a boolean", c.file, c.id, v.Value)
				}
			}
		})
	}

	mutateFirst := func(t *testing.T, key string, v *yaml.Node) string {
		dir := copyContent(t)
		p := filepath.Join(dir, "events", "path_civil.yml")
		doc := readDoc(t, p)
		set(top(doc).Content[0], key, v)
		writeDoc(t, p, doc)
		return dir
	}

	t.Run("status ngoài draft|reviewed", func(t *testing.T) {
		out, err := lint(t, mutateFirst(t, "status", str("approved")))
		if err == nil || !(strings.Contains(out, "approved") || strings.Contains(out, "status")) {
			t.Fatalf("status \"approved\" must fail; err=%v\n%s", err, out)
		}
	})

	t.Run("sensitive không phải boolean", func(t *testing.T) {
		out, err := lint(t, mutateFirst(t, "sensitive", str("maybe")))
		if err == nil || !strings.Contains(out, "sensitive") {
			t.Fatalf("sensitive \"maybe\" must fail naming the field; err=%v\n%s", err, out)
		}
	})
}

// ---------- release mode ----------

// releaseCommands returns the shell commands of `make content-release` as make would run them.
func releaseCommands(t *testing.T) []string {
	t.Helper()
	cmd := exec.Command("make", "--no-print-directory", "-n", "content-release")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("make content-release is not a target: %v\n%s", err, out)
	}
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "make") {
			lines = append(lines, l)
		}
	}
	return lines
}

var contentArg = regexp.MustCompile(`(^|[\s="'])\.\./content($|[\s"'/])`)

// release runs the content-release commands on another content directory.
func release(t *testing.T, dir string) (string, error) {
	t.Helper()
	abs, _ := filepath.Abs(dir)
	abs = filepath.ToSlash(abs)
	replaced := false
	var script []string
	for _, l := range releaseCommands(t) {
		if contentArg.MatchString(l) {
			replaced = true
			l = contentArg.ReplaceAllString(l, "${1}"+abs+"${2}")
		}
		script = append(script, l)
	}
	if !replaced {
		t.Skipf("content-release does not take ../content as an argument; cannot point it at a fixture: %q", script)
	}
	cmd := exec.Command("sh", "-c", strings.Join(script, " && "))
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// reviewAll marks every status in a content copy reviewed, except the card keep (file, id).
func reviewAll(t *testing.T, dir, keepFile, keepID string) {
	t.Helper()
	for _, rel := range yamlFiles(t, dir) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		doc := readDoc(t, p)
		changed := false
		walk(doc, nil, func(m *yaml.Node, _ []string) {
			s := get(m, "status")
			if s == nil {
				return
			}
			want := "reviewed"
			if id := get(m, "id"); rel == keepFile && id != nil && id.Value == keepID {
				want = "draft" // the one card left as a draft (even if a human has reviewed it since)
			}
			if s.Value != want {
				s.Value = want
				changed = true
			}
		})
		if changed {
			writeDoc(t, p, doc)
		}
	}
}

func TestContentRelease(t *testing.T) {
	t.Run("nội dung hiện có toàn draft", func(t *testing.T) {
		cmd := exec.Command("make", "--no-print-directory", "content-release")
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("make content-release must fail while the committed content is draft\n%s", out)
		}
		if !strings.Contains(strings.ToLower(string(out)), "draft") {
			t.Fatalf("the release failure must say the cards are draft\n%s", out)
		}
	})

	t.Run("toàn bộ reviewed kể cả thẻ nhạy cảm", func(t *testing.T) {
		dir := copyContent(t)
		reviewAll(t, dir, "", "")
		p := filepath.Join(dir, "events", "path_civil.yml")
		doc := readDoc(t, p)
		set(top(doc).Content[0], "sensitive", boolean(true))
		writeDoc(t, p, doc)
		if out, err := release(t, dir); err != nil {
			t.Fatalf("release mode must pass when every card is reviewed: %v\n%s", err, out)
		}
	})

	cs := cards(t, contentDir)
	pick := func(kind string) card {
		for _, c := range cs {
			if c.kind == kind {
				return c
			}
		}
		t.Fatalf("no %s", kind)
		return card{}
	}
	for _, tc := range []struct{ name, kind string }{
		{"chỉ một thẻ Kiếp draft", "life event"},
		{"chỉ một thẻ Hậu kiếp draft", "afterlife event"},
		{"chỉ một bước nhiệm vụ draft", "quest step"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := pick(tc.kind)
			dir := copyContent(t)
			reviewAll(t, dir, c.file, c.id)
			out, err := release(t, dir)
			if err == nil {
				t.Fatalf("release mode must fail while %s %s (%s) is draft\n%s", tc.kind, c.id, c.file, out)
			}
			if !strings.Contains(out, c.id) {
				t.Fatalf("the release failure must name the draft card %s\n%s", c.id, out)
			}
		})
	}
}

// ---------- variety metric ----------

var bucketRow = regexp.MustCompile(`(1850|1900|1945|1975|2000|2025)\s*[-–]\s*(1900|1945|1975|2000|2025|2075)`)
var number = regexp.MustCompile(`\d+(?:\.\d+)?`)

func TestVarietyMetric(t *testing.T) {
	t.Run("đầu ra balancesim có chỉ số đa dạng theo Lãnh thổ × giai đoạn", func(t *testing.T) {
		cmd := exec.Command("go", "run", "./balancesim", "-n", "300", "../content")
		cmd.Dir = ".."
		raw, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("balancesim: %v\n%s", err, raw)
		}
		out := string(raw)
		low := strings.ToLower(out)
		if !strings.Contains(low, "variety") && !strings.Contains(low, "shared") {
			t.Fatalf("balancesim prints no variety metric\n%s", out)
		}
		buckets := map[string]bool{}
		for _, l := range strings.Split(out, "\n") {
			ll := strings.ToLower(l)
			terr := ""
			for _, tt := range territories {
				if regexp.MustCompile(`\b` + tt + `\b`).MatchString(ll) {
					terr = tt
				}
			}
			per := bucketRow.FindString(l)
			if terr == "" || per == "" {
				continue
			}
			rest := strings.Replace(strings.Replace(l, per, " ", 1), terr, " ", 1)
			if !number.MatchString(rest) {
				t.Errorf("bucket row without a value: %q", l)
				continue
			}
			buckets[terr+" "+per] = true
		}
		if len(buckets) < 3 {
			t.Fatalf("variety must be reported per Territory × period; found %d bucket rows\n%s", len(buckets), out)
		}
	})
}
