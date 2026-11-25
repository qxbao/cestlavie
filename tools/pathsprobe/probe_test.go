// Loại đầu vào: Pursuit của sáu con đường (3 sáng, 3 tối) trong content/, sự kiện/thẻ theo kỷ nguyên 1850–2075, sự kiện theo Territory (9 Territory thật), từ khoá lỗi thời đại (chứng khoán ở Bắc Kỳ 1850, internet/tiền mã hoá trước thời của nó), sự kiện bắt giữ và các nhánh tiếp nối (hối lộ, trốn, chỉ điểm/đổi phe, ngồi tù), mã Go không gắn với từng con đường, lệnh tools/balancesim (cờ N, mặc định ≥10k, bảng trung vị/độ phân tán theo trục Legacy), thời gian mô phỏng ngoại suy cho 10k Lives
//
// Black-box probe for phase 3b (six proof paths + balance simulator). It only uses public
// entry points: the committed content/ tree (YAML events and Pursuits in the phase-3a format),
// the contentlint command, the tools/balancesim command (its -h help and its printed report),
// and the Go sources under server/ (searched for path ids). It does not call engine functions.
// The balance target itself is asserted by make check-slow, not here (ADR 0004).
package pathsprobe_test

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
	"testing"
	"time"

	"github.com/expr-lang/expr"
	"gopkg.in/yaml.v3"
)

const root = "../.."

var contentDir = filepath.Join(root, "content")

// ---------- content model (read generically from YAML, schema of phase 3a) ----------

type outcome struct {
	Text string
	Then string
}

type choice struct {
	ID       string
	Label    string
	When     string
	Outcomes []outcome
}

type event struct {
	File     string
	ID       string
	Title    string
	Text     string
	When     string
	Pursuits []string
	Weight   float64
	HasW     bool
	Choices  []choice
	Outcomes []outcome
	Raw      map[string]any
}

type pursuit struct {
	ID     string
	Name   string
	When   string
	MinAge int
	MaxAge int
	Dflt   bool
}

func str(m map[string]any, k string) string {
	if v, ok := m[k]; ok && v != nil {
		return fmt.Sprint(v)
	}
	return ""
}

func num(m map[string]any, k string) (float64, bool) {
	switch v := m[k].(type) {
	case int:
		return float64(v), true
	case float64:
		return v, true
	}
	return 0, false
}

func outcomesOf(v any) []outcome {
	var out []outcome
	list, _ := v.([]any)
	for _, it := range list {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, outcome{Text: str(m, "text"), Then: str(m, "then")})
	}
	return out
}

func loadContent(t *testing.T) ([]event, []pursuit) {
	t.Helper()
	var events []event
	var pursuits []pursuit
	err := filepath.WalkDir(contentDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "schema" || d.Name() == "world" {
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(p); ext != ".yml" && ext != ".yaml" {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var list []map[string]any
		if yaml.Unmarshal(raw, &list) != nil {
			return nil // not a list file (life.yml etc.)
		}
		for _, m := range list {
			if _, isPursuit := m["growth"]; isPursuit || (m["min_age"] != nil && m["max_age"] != nil && m["outcomes"] == nil && m["choices"] == nil) {
				mn, _ := num(m, "min_age")
				mx, ok := num(m, "max_age")
				if !ok {
					mx = 120
				}
				dflt, _ := m["default"].(bool)
				pursuits = append(pursuits, pursuit{ID: str(m, "id"), Name: str(m, "name"), When: str(m, "when"), MinAge: int(mn), MaxAge: int(mx), Dflt: dflt})
				continue
			}
			if m["outcomes"] == nil && m["choices"] == nil {
				continue
			}
			e := event{File: p, ID: str(m, "id"), Title: str(m, "title"), Text: str(m, "text"), When: str(m, "when"), Raw: m}
			e.Weight, e.HasW = num(m, "weight")
			if ps, ok := m["pursuits"].([]any); ok {
				for _, x := range ps {
					e.Pursuits = append(e.Pursuits, fmt.Sprint(x))
				}
			}
			e.Outcomes = outcomesOf(m["outcomes"])
			if cs, ok := m["choices"].([]any); ok {
				for _, c := range cs {
					cm, ok := c.(map[string]any)
					if !ok {
						continue
					}
					e.Choices = append(e.Choices, choice{ID: str(cm, "id"), Label: str(cm, "label"), When: str(cm, "when"), Outcomes: outcomesOf(cm["outcomes"])})
				}
			}
			events = append(events, e)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk content: %v", err)
	}
	if len(events) == 0 || len(pursuits) == 0 {
		t.Fatalf("content/ must hold events and Pursuits (found %d events, %d Pursuits)", len(events), len(pursuits))
	}
	return events, pursuits
}

// ---------- world (Territories and their year rows) ----------

type terr struct {
	ID    string
	Years map[int]map[string]any
}

func loadWorld(t *testing.T) []terr {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(contentDir, "world", "*.yml"))
	var out []terr
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var doc struct {
			Territory string                 `yaml:"territory"`
			Years     map[int]map[string]any `yaml:"years"`
		}
		if yaml.Unmarshal(raw, &doc) != nil || doc.Territory == "" {
			continue
		}
		out = append(out, terr{ID: doc.Territory, Years: doc.Years})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if len(out) < 9 {
		t.Fatalf("expected the 9 MVP Territories in content/world, found %d", len(out))
	}
	return out
}

func rowValue(row map[string]any, k string) float64 {
	if l, ok := row[k].([]any); ok && len(l) > 0 {
		switch v := l[0].(type) {
		case int:
			return float64(v)
		case float64:
			return v
		}
	}
	return 0
}

func env(tr terr, year, age int, pursuitID string) map[string]any {
	row := tr.Years[year]
	skills := map[string]any{}
	for _, s := range []string{"scholarship", "commerce", "combat", "craft", "persuasion", "deception", "stealth", "spirituality"} {
		skills[s] = 50
	}
	alive := map[string]any{}
	for _, r := range []string{"parent", "sibling", "spouse", "child", "friend", "enemy", "accomplice", "patron"} {
		alive[r] = 1
	}
	return map[string]any{
		"age": age, "year": year,
		"health": 60, "happiness": 50, "relations": 50, "knowledge": 50,
		"wealth": 40, "power": 30, "renown": 20, "heat": 30, "underworld": 30,
		"skills": skills, "alive": alive,
		"standing": "free", "territory": tr.ID,
		"pursuit": pursuitID, "secondary": "",
		"gdp": rowValue(row, "gdp") / 1000, "gini": rowValue(row, "gini"),
	}
}

// eval returns (value, ok). ok=false when the condition cannot be decided with the probe's env
// (e.g. it uses a variable the probe does not know); callers pick the lenient side.
func eval(cond string, e map[string]any) (bool, bool) {
	if strings.TrimSpace(cond) == "" {
		return true, true
	}
	prog, err := expr.Compile(cond)
	if err != nil {
		return false, false
	}
	v, err := expr.Run(prog, e)
	if err != nil {
		return false, false
	}
	b, ok := v.(bool)
	return b, ok
}

// yearGate honours explicit year/Territory fields if the content format grew any.
func yearGate(m map[string]any, year int, territory string) bool {
	for _, k := range []string{"min_year", "from_year", "year_from", "from"} {
		if v, ok := num(m, k); ok && year < int(v) {
			return false
		}
	}
	for _, k := range []string{"max_year", "to_year", "year_to", "to"} {
		if v, ok := num(m, k); ok && year > int(v) {
			return false
		}
	}
	if ts, ok := m["territories"].([]any); ok && len(ts) > 0 {
		hit := false
		for _, x := range ts {
			if fmt.Sprint(x) == territory {
				hit = true
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

func (e event) forPursuit(ids map[string]bool) bool {
	for _, p := range e.Pursuits {
		if ids[p] {
			return true
		}
	}
	if len(e.Pursuits) == 0 {
		for id := range ids {
			if strings.Contains(e.When, `"`+id+`"`) || strings.Contains(e.When, `'`+id+`'`) {
				return true
			}
		}
	}
	return false
}

// ---------- the six proof paths ----------

type path struct {
	Key  string
	Dark bool
	Re   *regexp.Regexp
}

// Order matters: a "corrupt official" also looks like an official, a "con artist" like a crime.
var paths = []path{
	{"corrupt_official", true, regexp.MustCompile(`corrupt|tham quan|quan tham|tham nhũng|nhũng nhiễu|bribe|graft|embezzl`)},
	{"con_artist", true, regexp.MustCompile(`con_?artist|con_?man|swindl|grift|fraud|scam|lừa đảo|lừa lọc|bịp|giả danh|lừa`)},
	{"organized_crime", true, regexp.MustCompile(`crime|criminal|gang|mob|mafia|syndicate|cartel|triad|băng|giang hồ|xã hội đen|tội phạm|anh chị`)},
	{"military", false, regexp.MustCompile(`military|soldier|army|warrior|officer|binh nghiệp|nhà binh|lính|quân ngũ|quân đội|võ quan|chinh chiến|nhập ngũ`)},
	{"civil_service", false, regexp.MustCompile(`exam|civil|official|mandarin|bureaucra|study|scholar|thi cử|khoa cử|khoa bảng|quan lộ|quan trường|công chức|đèn sách|sĩ tử|làm quan`)},
	{"trade", false, regexp.MustCompile(`trade|trader|merchant|commerce|business|buôn|thương nhân|thương lái|kinh doanh|thương mại`)},
}

func classify(t *testing.T, ps []pursuit) map[string][]pursuit {
	t.Helper()
	out := map[string][]pursuit{}
	for _, p := range ps {
		if p.Dflt {
			continue
		}
		s := strings.ToLower(p.ID + " " + p.Name)
		for _, pa := range paths {
			if pa.Re.MatchString(s) {
				out[pa.Key] = append(out[pa.Key], p)
				break
			}
		}
	}
	return out
}

func idSet(ps []pursuit) map[string]bool {
	m := map[string]bool{}
	for _, p := range ps {
		m[p.ID] = true
	}
	return m
}

// eligible: events of this path that can fire for an adult of the Territory–year.
func eligible(events []event, ps []pursuit, tr terr, year int) []string {
	var ids []string
	for _, p := range ps {
		for _, age := range []int{20, 35, 50} {
			if age < p.MinAge || age > p.MaxAge {
				continue
			}
			en := env(tr, year, age, p.ID)
			if ok, decided := eval(p.When, en); decided && !ok {
				continue
			}
			for _, e := range events {
				if !e.forPursuit(map[string]bool{p.ID: true}) || !yearGate(e.Raw, year, tr.ID) {
					continue
				}
				if ok, decided := eval(e.When, en); decided && !ok {
					continue
				}
				ids = append(ids, e.ID)
			}
		}
	}
	sort.Strings(ids)
	return dedup(ids)
}

func dedup(s []string) []string {
	var out []string
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}

func buildTool(t *testing.T, pkg string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), filepath.Base(pkg))
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, pkg)
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", pkg, err, out)
	}
	return bin
}

func TestSixPathsProbe(t *testing.T) {
	events, pursuits := loadContent(t)
	world := loadWorld(t)
	byPath := classify(t, pursuits)

	t.Run("Pursuit của sáu con đường sáng và tối", func(t *testing.T) {
		for _, pa := range paths {
			if len(byPath[pa.Key]) == 0 {
				var all []string
				for _, p := range pursuits {
					all = append(all, p.ID+" ("+p.Name+")")
				}
				t.Errorf("no Pursuit found for the %s path (dark=%v) among %v", pa.Key, pa.Dark, all)
			}
		}
	})

	t.Run("contentlint trên nội dung thật", func(t *testing.T) {
		bin := buildTool(t, "./contentlint")
		out, err := exec.Command(bin, contentDir).CombinedOutput()
		if err != nil {
			t.Fatalf("committed content must pass contentlint: %v\n%s", err, out)
		}
	})

	t.Run("mã Go không gắn với từng con đường", func(t *testing.T) {
		var ids []string
		for _, pa := range paths {
			for _, p := range byPath[pa.Key] {
				ids = append(ids, p.ID)
			}
		}
		if len(ids) == 0 {
			t.Skip("no path Pursuits found (reported above)")
		}
		_ = filepath.WalkDir(filepath.Join(root, "server"), func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "gen" || d.Name() == "sqlcgen" || d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			raw, _ := os.ReadFile(p)
			src := string(raw)
			for _, id := range ids {
				if strings.Contains(src, `"`+id+`"`) || strings.Contains(src, "`"+id+"`") {
					t.Errorf("%s names the path Pursuit %q: paths must be content only", p, id)
				}
			}
			return nil
		})
	})

	years := []int{1850, 1880, 1910, 1940, 1970, 2000, 2030, 2075}

	t.Run("sự kiện theo kỷ nguyên và Territory", func(t *testing.T) {
		for _, pa := range paths {
			ps := byPath[pa.Key]
			if len(ps) == 0 {
				continue
			}
			for _, tr := range world {
				for _, y := range years {
					if _, ok := tr.Years[y]; !ok {
						t.Errorf("world table %s lacks year %d", tr.ID, y)
						continue
					}
					if len(eligible(events, ps, tr, y)) == 0 {
						t.Errorf("%s path (%v): no event/card can fire for an adult in %s, %d", pa.Key, idsOf(ps), tr.ID, y)
					}
				}
			}
		}
	})

	t.Run("hương vị kỷ nguyên khác nhau 1850 và 2050", func(t *testing.T) {
		for _, pa := range paths {
			ps := byPath[pa.Key]
			if len(ps) == 0 {
				continue
			}
			for _, tr := range world {
				old := eligible(events, ps, tr, 1850)
				mod := eligible(events, ps, tr, 2050)
				if len(old) > 0 && strings.Join(old, ",") == strings.Join(mod, ",") {
					t.Errorf("%s path in %s: the same events fire in 1850 and 2050 (%v); era flavor expected", pa.Key, tr.ID, old)
				}
			}
		}
	})

	t.Run("từ khoá lỗi thời đại", func(t *testing.T) {
		digital := regexp.MustCompile(`internet|mạng xã hội|email|e-mail|thư điện tử|tiền điện tử|tiền mã hoá|tiền mã hóa|tiền ảo|bitcoin|crypto|smartphone|điện thoại di động|điện thoại thông minh|online|trực tuyến|hacker|tin tặc|thẻ tín dụng`)
		stock := regexp.MustCompile(`cổ phiếu|chứng khoán|sàn giao dịch|thị trường cổ phần|stock`)
		type rule struct {
			re    *regexp.Regexp
			years []int
			terrs func(string) bool
			what  string
		}
		rules := []rule{
			{digital, []int{1850, 1900, 1950}, func(string) bool { return true }, "digital-age"},
			{stock, []int{1850}, func(id string) bool { return strings.HasPrefix(id, "vietnam") }, "stock-market"},
		}
		allP := append([]pursuit{{ID: "", MinAge: 0, MaxAge: 120}}, pursuits...)
		for _, e := range events {
			parts := []struct {
				when string
				text string
			}{}
			base := strings.ToLower(e.Title + " " + e.Text)
			if len(e.Choices) == 0 {
				var b strings.Builder
				for _, o := range e.Outcomes {
					b.WriteString(" " + o.Text)
				}
				parts = append(parts, struct{ when, text string }{"", base + strings.ToLower(b.String())})
			}
			for _, c := range e.Choices {
				var b strings.Builder
				b.WriteString(base + " " + strings.ToLower(c.Label))
				for _, o := range c.Outcomes {
					b.WriteString(" " + strings.ToLower(o.Text))
				}
				parts = append(parts, struct{ when, text string }{c.When, b.String()})
			}
			for _, part := range parts {
				for _, r := range rules {
					if !r.re.MatchString(part.text) {
						continue
					}
					for _, tr := range world {
						if !r.terrs(tr.ID) {
							continue
						}
						for _, y := range r.years {
							if !yearGate(e.Raw, y, tr.ID) {
								continue
							}
							for _, p := range allP {
								if len(e.Pursuits) > 0 && !e.forPursuit(map[string]bool{p.ID: true}) {
									continue
								}
								if p.ID != "" {
									if ok, decided := eval(p.When, env(tr, y, 35, p.ID)); decided && !ok {
										continue
									}
								}
								en := env(tr, y, 35, p.ID)
								okE, decE := eval(e.When, en)
								okC, decC := eval(part.when, en)
								if decE && okE && decC && okC {
									t.Errorf("event %s (%s) has %s text yet can fire in %s, %d (pursuit %q)", e.ID, e.File, r.what, tr.ID, y, p.ID)
									goto nextRule
								}
							}
						}
					}
				nextRule:
				}
			}
		}
	})

	t.Run("bắt giữ có ít nhất ba nhánh tiếp nối", func(t *testing.T) {
		arrest := regexp.MustCompile(`arrest|bắt giữ|bị bắt|tóm gọn|bị tóm|còng tay|tạm giam|câu lưu|tống giam|sa lưới|bắt quả tang|công an ập|cảnh sát ập|lính ập`)
		cats := []struct {
			name string
			re   *regexp.Regexp
		}{
			{"bribe", regexp.MustCompile(`bribe|hối lộ|đút lót|lót tay|chạy án|mua chuộc|bôi trơn|đấm mõm|phong bì`)},
			{"flee", regexp.MustCompile(`flee|escape|abscond|trốn|bỏ chạy|vượt ngục|tẩu thoát|lẩn|chạy sang|bỏ xứ`)},
			{"switch sides", regexp.MustCompile(`inform|snitch|testify|cooperat|switch|turn_?coat|khai|chỉ điểm|tố giác|làm chứng|hợp tác|cộng tác|đổi phe|chim mồi|phản bội|bán đứng|làm tay trong`)},
			{"prison", regexp.MustCompile(`prison|jail|serve|plead|sentence|tù|chịu án|thụ án|nhận tội|cải tạo|lao động khổ sai|khổ sai|đi đày`)},
			{"defend", regexp.MustCompile(`lawyer|deny|defend|trial|luật sư|chối|cãi|kháng án|hầu toà|hầu tòa`)},
			{"resist", regexp.MustCompile(`resist|fight|shoot|chống trả|chống cự|đánh trả|liều mạng`)},
			{"patron", regexp.MustCompile(`patron|connection|quan hệ|ô dù|chống lưng|cầu cứu|nhờ vả|đàn anh`)},
		}
		var dark []pursuit
		for _, pa := range paths {
			if pa.Dark {
				dark = append(dark, byPath[pa.Key]...)
			}
		}
		if len(dark) == 0 {
			t.Fatal("no dark-path Pursuits found")
		}
		darkIDs := idSet(dark)
		found := map[string]bool{}
		var arrestEvents []string
		for _, e := range events {
			head := strings.ToLower(e.ID + " " + e.Title + " " + e.Text)
			if !arrest.MatchString(head) {
				continue
			}
			if len(e.Pursuits) > 0 && !e.forPursuit(darkIDs) {
				continue
			}
			arrestEvents = append(arrestEvents, e.ID)
			for _, c := range e.Choices {
				s := strings.ToLower(c.ID + " " + c.Label)
				for _, cat := range cats {
					if cat.re.MatchString(s) {
						found[cat.name] = true
					}
				}
			}
		}
		if len(arrestEvents) == 0 {
			t.Fatal("dark paths have no arrest event (id/title/text mentioning an arrest)")
		}
		if len(found) < 3 {
			t.Errorf("arrest events %v offer continuations %v; want at least three kinds (bribe, flight, informant/switch sides, prison life…)", arrestEvents, keys(found))
		}
	})

	t.Run("lệnh balancesim: cờ N và bảng Legacy theo trục", func(t *testing.T) {
		bin := buildTool(t, "./balancesim")
		help, _ := exec.Command(bin, "-h").CombinedOutput()
		flagName, dflt := livesFlag(string(help))
		if flagName == "" {
			t.Fatalf("balancesim -h must list an integer flag for the number of Lives per path (N); got:\n%s", help)
		}
		if dflt < 10000 {
			t.Errorf("balancesim must run at least 10k Lives per path by default; -%s defaults to %d", flagName, dflt)
		}

		run := func(n int) (string, time.Duration) {
			start := time.Now()
			cmd := exec.Command(bin, "-"+flagName, strconv.Itoa(n))
			cmd.Dir = ".."
			out, err := cmd.CombinedOutput()
			el := time.Since(start)
			if err != nil {
				cmd = exec.Command(bin, "-"+flagName, strconv.Itoa(n), contentDirFromTools)
				cmd.Dir = ".."
				start = time.Now()
				out2, err2 := cmd.CombinedOutput()
				el = time.Since(start)
				if err2 != nil {
					t.Fatalf("balancesim -%s %d failed: %v\n%s\n(with content dir: %v\n%s)", flagName, n, err, out, err2, out2)
				}
				out = out2
			}
			return string(out), el
		}

		small, tSmall := run(50)
		report, tBig := run(550)
		_ = small
		low := strings.ToLower(report)

		for _, axis := range []struct{ name, re string }{
			{"wealth", `wealth|của cải|tài sản`},
			{"power", `power|quyền lực`},
			{"longevity", `longevity|tuổi thọ`},
			{"happiness", `happiness|hạnh phúc`},
			{"lineage", `lineage|dòng dõi|hậu duệ`},
			{"historical mark", `historical|history|dấu ấn lịch sử`},
		} {
			if !regexp.MustCompile(axis.re).MatchString(low) {
				t.Errorf("balancesim report must show the %s Legacy axis", axis.name)
			}
		}
		if !regexp.MustCompile(`median|trung vị|p50`).MatchString(low) {
			t.Errorf("balancesim report must print per-axis medians")
		}
		if !regexp.MustCompile(`spread|iqr|stddev|std|σ|sd\b|mad|variance|p90|p10|p25|p75|percentile|độ phân tán|phương sai`).MatchString(low) {
			t.Errorf("balancesim report must print a spread per axis")
		}
		for _, pa := range paths {
			hit := pa.Re.MatchString(low) || strings.Contains(low, pa.Key)
			for _, p := range byPath[pa.Key] {
				if strings.Contains(low, strings.ToLower(p.ID)) || (p.Name != "" && strings.Contains(low, strings.ToLower(p.Name))) {
					hit = true
				}
			}
			if !hit {
				t.Errorf("balancesim report must have a row/section for the %s path", pa.Key)
			}
		}
		nums := regexp.MustCompile(`-?\d+(\.\d+)?`).FindAllString(report, -1)
		if len(nums) < 6*6*2 {
			t.Errorf("balancesim report has %d numbers; expected a median and a spread for 6 axes × 6 paths:\n%s", len(nums), report)
		}

		t.Run("thời gian mô phỏng ngoại suy cho 10k Lives", func(t *testing.T) {
			perLives := tBig - tSmall // 500 Lives per path, fixed start-up cost removed
			projected := perLives * 20
			t.Logf("500 Lives/path: %v → projected 10k Lives/path: %v", perLives, projected)
			// Wall time is measured while make check runs every package in parallel, so a busy machine
			// inflates it: warn above the 60 s target, fail only above twice that (same rule as make check).
			switch {
			case projected > 120*time.Second:
				t.Errorf("balancesim projects %v for 10k Lives per path; the slow gate must stay under 60 s", projected)
			case projected > 60*time.Second:
				t.Logf("WARNING: balancesim projects %v for 10k Lives per path (target 60 s); the machine may be busy", projected)
			}
		})
	})
}

const contentDirFromTools = "../content"

var helpFlag = regexp.MustCompile(`^\s+-(\S+)(?:\s+(\S+))?\s*$`)

// livesFlag finds the integer flag that sets N (Lives per path) in Go flag -h output.
func livesFlag(help string) (string, int) {
	lines := strings.Split(strings.ReplaceAll(help, "\r\n", "\n"), "\n")
	nameRe := regexp.MustCompile(`(?i)^(n|lives|runs|count|samples|iterations|per-?path|lives-?per-?path|num)$`)
	usageRe := regexp.MustCompile(`(?i)lives|kiếp|runs|simulations|per path|samples`)
	defRe := regexp.MustCompile(`\(default (\d+)\)`)
	best, bestDef := "", 0
	for i, ln := range lines {
		m := helpFlag.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		typ := m[2]
		if typ != "int" && typ != "uint" && typ != "int64" && typ != "uint64" && typ != "value" {
			continue
		}
		usage := ""
		for j := i + 1; j < len(lines) && !helpFlag.MatchString(lines[j]); j++ {
			usage += " " + lines[j]
		}
		if !nameRe.MatchString(m[1]) && !usageRe.MatchString(usage) {
			continue
		}
		d := 0
		if dm := defRe.FindStringSubmatch(usage); dm != nil {
			d, _ = strconv.Atoi(dm[1])
		}
		if best == "" || usageRe.MatchString(usage) {
			best, bestDef = m[1], d
		}
	}
	return best, bestDef
}

func idsOf(ps []pursuit) []string {
	var s []string
	for _, p := range ps {
		s = append(s, p.ID)
	}
	return s
}

func keys(m map[string]bool) []string {
	var s []string
	for k := range m {
		s = append(s, k)
	}
	sort.Strings(s)
	return s
}
