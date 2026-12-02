// Command polishcheck is the guardrail of the voice-polish pass (.agents/skills/vi-voice-polish): it
// compares every changed player-text file with a base revision (default HEAD) and fails when the pass
// changed anything but player-facing wording.
//
//	cd tools && go run ./polishcheck -todo [files...]   # what still needs polishing (skips units already done)
//	cd tools && go run ./polishcheck                    # guardrail: compare the working tree with HEAD
//	cd tools && go run ./polishcheck -base main         # or with another revision
//	cd tools && go run ./polishcheck -record files...   # mark the polished files' units as done (ledger.go)
//	cd tools && go run ./polishcheck -pass refine -todo|-record [-only card,card] files...   # the refine pass's own ledger
//
// Errors (exit 1): a change outside the text fields (ids, conditions, effects, weights, status, scene
// tags, anchors, layout of the YAML), a file outside the polishable set, a {placeholder} added or lost,
// English system words or an old-style tone mark in a changed text, a changed key or fixed display name
// in web/src/i18n.ts. Warnings: a text whose length changed a lot, new moralising words, and changed
// cards that are sensitive or already human-reviewed (for a human to glance at).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

func main() {
	base := flag.String("base", "HEAD", "git revision to compare with")
	root := flag.String("root", "..", "repository root")
	todoMode := flag.Bool("todo", false, "list the text units not yet polished (or changed since), in the given files or all")
	recordMode := flag.Bool("record", false, "record every text unit of the given files as done at its current wording")
	pass := flag.String("pass", "polish", "which pass's ledger -todo and -record use: polish or refine")
	onlyFlag := flag.String("only", "", "with -record: comma-separated unit keys (card id paths) to record, not the whole file")
	flag.Parse()
	files := flag.Args()
	if _, ok := ledgers[*pass]; !ok {
		fmt.Fprintln(os.Stderr, "polishcheck: -pass must be polish or refine")
		os.Exit(2)
	}
	var only []string
	if *onlyFlag != "" {
		only = strings.Split(*onlyFlag, ",")
	}
	switch {
	case *todoMode:
		if err := todo(*root, *pass, files, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "polishcheck:", err)
			os.Exit(2)
		}
		return
	case *recordMode:
		if err := record(*root, *pass, files, only, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, "polishcheck:", err)
			os.Exit(2)
		}
		return
	}
	r, err := run(*root, *base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "polishcheck:", err)
		os.Exit(2)
	}
	r.print(os.Stdout)
	if len(r.errors) > 0 {
		os.Exit(1)
	}
}

// Polishable is where the voice pass may write player text.
const briefsDir = "content/briefs"

var polishable = []string{"content/events/", "content/afterlife/", briefsDir + "/", "content/pursuits.yml", "content/life.yml", "web/src/i18n.ts"}

func isPolishable(p string) bool {
	return slices.ContainsFunc(polishable, func(x string) bool { return p == x || strings.HasSuffix(x, "/") && strings.HasPrefix(p, x) })
}

// textKey reports whether a mapping key holds player-facing wording.
func textKey(k string) bool {
	switch k {
	case "title", "name", "text", "label", "why", "hint", "prefix", "luck", "death", "betrayal", "child", "meet", "dissolution", "names":
		return true
	}
	for _, suf := range []string{"_text", "_title", "_continue", "_stay", "_label"} {
		if strings.HasSuffix(k, suf) {
			return true
		}
	}
	return false
}

func yamlTextKey(file, path, key string) bool {
	if !strings.HasPrefix(file, briefsDir+"/") {
		return textKey(key)
	}
	// YAML document -> facts sequence -> one fact's note -> its Vietnamese text.
	factPath, ok := strings.CutPrefix(path, "[0].facts[")
	if !ok {
		return false
	}
	_, field, _ := strings.Cut(factPath, "]")
	return field == ".note.text"
}

type report struct {
	errors, warnings, changed, info []string
	// verdicts: card key -> reviewer ("human" | "ai") -> latest verdict ("ok" | "flag"), from the review
	// files of the working tree. A status change is legitimate only when a verdict backs it.
	verdicts map[string]map[string]string
}

func (r *report) errf(f string, a ...any)  { r.errors = append(r.errors, fmt.Sprintf(f, a...)) }
func (r *report) warnf(f string, a ...any) { r.warnings = append(r.warnings, fmt.Sprintf(f, a...)) }

func (r *report) print(w io.Writer) {
	for _, c := range r.changed {
		fmt.Fprintln(w, "CHANGED", c)
	}
	for _, s := range r.info {
		fmt.Fprintln(w, "REVIEW ", s)
	}
	for _, s := range r.warnings {
		fmt.Fprintln(w, "WARN   ", s)
	}
	for _, s := range r.errors {
		fmt.Fprintln(w, "ERROR  ", s)
	}
	fmt.Fprintf(w, "polishcheck: %d texts changed, %d warnings, %d errors\n", len(r.changed), len(r.warnings), len(r.errors))
}

func git(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, stderr.String())
	}
	return out, nil
}

func run(root, base string) (*report, error) {
	out, err := git(root, "diff", "--name-only", base, "--", "content", "web/src/i18n.ts")
	if err != nil {
		return nil, err
	}
	untracked, err := git(root, "ls-files", "--others", "--exclude-standard", "--", "content")
	if err != nil {
		return nil, err
	}
	r := &report{}
	if r.verdicts, err = loadVerdicts(root); err != nil {
		return nil, err
	}
	for _, p := range strings.Fields(string(untracked)) {
		if isLedgerFile(p) || isVerdictFile(p) {
			continue
		}
		r.errf("%s: new file; the voice pass only edits existing text", p)
	}
	for _, p := range strings.Fields(string(out)) {
		if isLedgerFile(p) || isVerdictFile(p) {
			continue // the polish ledger (-record) and the review verdicts (review page, contentreview)
		}
		if !isPolishable(p) {
			r.errf("%s: outside the polishable files (events, afterlife, briefs, pursuits.yml, life.yml, web/src/i18n.ts)", p)
			continue
		}
		old, err := git(root, "show", base+":"+p)
		if err != nil {
			r.errf("%s: not in %s; the voice pass does not add or rename files", p, base)
			continue
		}
		cur, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			r.errf("%s: deleted; the voice pass does not delete files", p)
			continue
		}
		if strings.HasSuffix(p, ".ts") {
			compareI18n(r, p, string(old), string(cur))
		} else {
			compareYAML(r, p, old, cur)
		}
	}
	return r, nil
}

func compareYAML(r *report, file string, old, cur []byte) {
	var a, b yaml.Node
	if err := yaml.Unmarshal(old, &a); err != nil {
		r.errf("%s: base does not parse: %v", file, err)
		return
	}
	if err := yaml.Unmarshal(cur, &b); err != nil {
		r.errf("%s: does not parse any more: %v", file, err)
		return
	}
	walk(r, file, "", &a, &b, false, nil)
}

// card carries what the warnings need about the card a text belongs to.
type card struct {
	id                  string
	sensitive, reviewed bool
}

func cardOf(n *yaml.Node, parent *card) *card {
	if n.Kind != yaml.MappingNode {
		return parent
	}
	c := card{}
	found, hasStatus := false, false
	for i := 0; i+1 < len(n.Content); i += 2 {
		switch n.Content[i].Value {
		case "id":
			c.id, found = n.Content[i+1].Value, true
		case "sensitive":
			c.sensitive = n.Content[i+1].Value == "true"
		case "status":
			c.reviewed, hasStatus = n.Content[i+1].Value == "reviewed", true
		}
	}
	if !found {
		return parent
	}
	if parent != nil { // a choice or a quest step inside a card: it shares the card's review state
		c.id = parent.id + "/" + c.id
		c.sensitive = c.sensitive || parent.sensitive
		if !hasStatus {
			c.reviewed = parent.reviewed
		}
	}
	return &c
}

// walk compares two YAML trees: they must be identical except for the scalar values of text keys.
func walk(r *report, file, path string, a, b *yaml.Node, inText bool, c *card) {
	where := file + ":" + fmt.Sprint(b.Line) + " " + path
	if a.Kind != b.Kind || a.Tag != b.Tag && !(inText && a.Kind == yaml.ScalarNode) || a.Anchor != b.Anchor {
		r.errf("%s: structure changed (kind, tag or anchor)", where)
		return
	}
	if a.Kind == yaml.AliasNode {
		if a.Value != b.Value {
			r.errf("%s: alias changed (*%s -> *%s)", where, a.Value, b.Value)
		}
		return
	}
	if a.Kind == yaml.ScalarNode {
		if a.Value == b.Value {
			return
		}
		if !inText {
			if (path == "status" || strings.HasSuffix(path, ".status")) && c != nil && r.statusBacked(c.id, b.Value) {
				r.info = append(r.info, fmt.Sprintf("%s %s: %s -> %s (backed by a review verdict)", where, c.id, a.Value, b.Value))
				return
			}
			r.errf("%s: %q -> %q is not player text; only wording may change", where, a.Value, b.Value)
			return
		}
		checkText(r, where, a.Value, b.Value, c)
		return
	}
	if len(a.Content) != len(b.Content) {
		r.errf("%s: entries added or removed (%d -> %d)", where, len(a.Content), len(b.Content))
		return
	}
	c = cardOf(b, c)
	for i := range a.Content {
		var child string
		isText := inText
		if a.Kind == yaml.MappingNode {
			if i%2 == 0 { // a key
				if a.Content[i].Value != b.Content[i].Value {
					r.errf("%s: key %q renamed to %q", where, a.Content[i].Value, b.Content[i].Value)
					return
				}
				continue
			}
			k := a.Content[i-1].Value
			child = strings.TrimPrefix(path+"."+k, ".")
			isText = yamlTextKey(file, child, k)
		} else {
			child = fmt.Sprintf("%s[%d]", path, i)
		}
		walk(r, file, child, a.Content[i], b.Content[i], isText, c)
	}
}

var (
	placeholder = regexp.MustCompile(`\{[a-z_]+\}`)
	// Old-style tone marks: the mark on the second vowel of a final oa/oe/uy (hoà, khoẻ, thuỷ).
	// "qu" is a consonant, so quỷ/quý are right in both styles: a u after q is never the first vowel.
	oldTone = regexp.MustCompile(`(?i)(o[àáảãạ]|o[èéẻẽẹ]|(?:^|[^q])u[ỳýỷỹỵ])(\s|$|[[:punct:]])`)
	// System words that must never reach a Vietnamese player.
	english = regexp.MustCompile(`\b(Heat|Legacy|Pursuit|Soul|Life|Afterlife|Realm|Deed|Imprint|Renown|Power|Wealth|Devotion|Underworld|Faith|Judgment|Gate|draft|reviewed)\b`)
	// Words that turn neutral narration into a verdict on the choice (ADR 0002: Faith judges, not the narrator).
	// Proper names written with every syllable capitalised. The ones in lowerOK are also common nouns
	// when lowercase (một sơn thần, miếu thổ địa), so only a capitalised first letter is checked.
	// Include the surrounding words when a single syllable also appears as an unrelated common word.
	properNames = []string{"Uổng Tử Thành", "Mông Sơn", "Thiên Đàng", "Luyện Ngục", "Hỏa Ngục", "Lâm Bô", "Vọng Hương Đài", "Thập Điện", "Diêm Vương", "Tịnh Độ", "Lục Đạo", "Thiên Đình",
		"Nam Thiên Môn", "Táo Quân", "Lăng Tiêu", "Ngọc Hoàng", "Mạnh Bà", "Nại Hà", "Ngân Hàng Địa Phủ", "Phong Đô", "Chuyển Luân Vương", "Long Vương",
		"Ngưu Đầu", "Mã Diện", "Vô Thường", "Địa Tạng", "Thành Hoàng", "Bàn Đào", "Nghiệt Kính", "Bạt Thiệt", "Tiễn Đao",
		"Thiết Thụ", "Chưng Lung", "Đồng Trụ", "Đao Sơn", "Băng Sơn", "Du Oa", "Ngưu Khanh", "Thạch Áp", "Thung Cữu",
		"Huyết Trì", "Trách Hình", "Hỏa Sơn", "Thạch Ma", "Đao Cứ", "Vô Gián", "Sơn Thần", "Hà Bá", "Thổ Địa",
		"sông Hồng", "Đại Nam", "Nam Định", "Hà Nội", "Sơn Tây", "Cờ Đen",
		"Bắc Kỳ", "Cần Vương", "Hòn Gai", "Phủ Lạng Thương", "Lạng Sơn", "Long Biên",
		"Đông Kinh Nghĩa Thục", "Hà Thành", "Cẩm Phả", "Yên Bái", "Hải Phòng", "Ba Đình",
		"Tuyên ngôn Độc lập", "Việt Nam Dân chủ Cộng hòa", "Điện Biên Phủ", "Genève", "Nhân Văn", "Giai Phẩm",
		"Triều Tiên", "Hàn Quốc", "Bình Nhưỡng", "Đế quốc Đại Hàn", "Đông Học", "Giáp Ngọ",
		"Indonesia", "Đông Ấn", "Aceh", "Krakatau", "Surabaya", "Bandung", "Jakarta", "Nusantara", "Kalimantan", "Nyepi",
		"Kartini", "Ki Hadjar Dewantara", "Taman Siswa", "Yogyakarta", "Đông Timor", "Timor-Leste", "Lombok", "Palu",
		"Paris", "Đông Đức", "Thái Bình", "Hà Tây", "Bắc Ninh", "Thái Nguyên",
		"Tây Đức", "Đức Quốc xã", "Cộng hòa Weimar", "Cộng hòa Dân chủ Đức", "Cộng hòa Liên bang Đức",
		"Berlin", "Leipzig", "Dresden", "Dessau", "Weimar", "Bauhaus", "sông Elbe", "sông Rhein",
		"Tổ chức Thương mại Thế giới", "Thăng Long", "Cát Linh", "Hà Đông", "Bát Tràng", "Đông Hồ",
		"Yagi", "Nghệ An", "Hà Tĩnh", "Văn Thân", "Công giáo", "Trung Kỳ",
		"Hàm Nghi", "Quảng Bình", "Hương Khê", "Vinh", "Đông Du", "Bến Thủy",
		"Đông Dương", "Xô Viết Nghệ Tĩnh", "Hưng Nguyên", "Thanh Hóa", "Liên Khu IV", "Quỳnh Lưu",
		"Đại Phong", "Trường Sơn", "Hàm Rồng", "Đồng Hới", "Nghệ Tĩnh", "Quang Trung",
		"Tiệp Khắc", "Quốc lộ 1", "Phong Nha", "Kẻ Bàng", "Nghi Sơn", "Việt Nam",
		"Đà Nẵng", "Lang Biang", "Đà Lạt", "Quảng Nam", "Quốc ngữ", "Hội An", "Thu Bồn",
		"Bến Hải", "Hiền Lương", "Mỹ Lai", "Buôn Ma Thuột", "Mỹ Sơn", "cầu Rồng",
		"Gia Định", "Nam Kỳ", "Chợ Lớn", "Mỹ Tho", "Giáp Thìn", "Gò Công",
		"Phú Riềng", "Sài Gòn", "Bến Thành", "Tây Ninh", "Cao Đài", "gốm Chăm", "Khmer", "Linda", "Cách mạng Tháng Tám",
		"Trường Giang", "Nam Kinh", "Thượng Hải", "Liêu Đông", "Bắc Kinh", "Sơn Đông", "Mãn Châu", "Thâm Quyến", "Tứ Xuyên",
		"Delhi", "Bombay", "Bengal", "Amritsar", "Dandi", "Calcutta", "Bhilai", "Punjab", "Bhopal", "Kochi", "Tamil Nadu", "Mumbai", "Diwali",
		"Rokeya Sakhawat Hossain", "Altaf Hussain Hali", "Sultan Jahan Begum", "Shah Jahan Begum", "Taj-ul-Masajid",
		"Christina Rossetti", "George Müller", "Bristol", "Florence Nightingale", "Krym", "Dương Văn Hội", "Ấn Quang",
		"Thái Hư", "Vũ Xương", "Ramakrishna", "Kali", "Dakshineswar",
		"Yamapuri", "Phạm Thiên", "Pretaloka", "Pitrloka", "Svarga", "Brahmaloka", "Patala", "Naraka", "Yamaloka", "Chitragupta", "Vaitarani", "Indra", "Ninh Thuận", "Rishikesh", "Varanasi", "Leicester", "New Jersey", "Kerala", "Bangalore", "Assam", "Gujarat",
		"Altai", "Ấn Độ", "Bắc Ireland", "Belfast", "Bộ Ấn Độ", "Bryansk", "Caribe", "Chernobyl", "Hoàng gia Anh", "Ireland", "Leningrad", "Liên minh châu Âu",
		"Liverpool", "London", "Moskva", "Petrograd", "Sabantuy", "Siberia", "Soho", "Suez", "Sydenham", "Tatarstan", "Thames", "Trái Đất", "Volga",
		"Chicago", "Ellis", "Hawaii", "Hoa Kỳ", "Katrina", "Mặt Trăng", "New York", "Trung Quốc",
		"Bắc Bộ", "Bắc Trung Bộ", "Nam Trung Bộ", "Nam Bộ", "Trung Phần", "Nam Phần",
		"Liên Xô", "Tây Nguyên", "Đông Âu",
		"Công xã Paris", "Đệ Nhị Cộng hòa", "Đệ Tam Cộng hòa", "Đệ Tứ Cộng hòa", "Đệ Ngũ Cộng hòa", "Đệ Nhị Đế chế", "Mặt trận Bình dân",
		"Vichy", "Marseille", "Lyon", "Bretagne", "Alsace", "Lorraine", "Verdun", "Strasbourg", "Bordeaux", "Corse", "Normandie",
		"Hội chợ Thế giới", "tháp Eiffel", "Pondichéry",
		"Yomi", "Hoàng Tuyền", "Tokoyo", "Thường Thế", "Núi Tổ Tiên", "Chốn Lạc Hồn", "Nhật Bản", "Thần đạo", "Mạc phủ",
		"Minh Trị", "Đại Chính", "Chiêu Hòa", "Bình Thành", "Lệnh Hòa", "Mãn Châu Quốc", "Quan Đông", "Hội Quốc Liên", "Triều Tiên",
		"Trân Châu Cảng", "Đài Loan", "Bình Nhưỡng", "Lư Cầu", "Phụng Thiên", "Tokyo", "Osaka", "Kyoto", "Hokkaido", "Okinawa",
		"Hiroshima", "Nagasaki", "Yokohama", "Tohoku", "Kyushu", "Fukushima", "Kanto", "Edo",
		"Na Uy", "Thụy Điển", "Bergen", "Eidsvoll", "Ekofisk", "Finnmark", "Finse", "Fosen", "Hovedbanen",
		"Lågheller", "Oslo", "Sámi", "Troms", "Utøya", "Biển Bắc", "Biển Barents", "Đại Tây Dương",
		"Alexander L. Kielland", "Kven", "Lillehammer", "Thế vận hội",
		"Bifrost", "Biển Trắng", "Christiania", "Hardanger", "Kola", "Lofoten", "Tromsø", "Trondheim", "Vesleofsen", "Voss",
		"Amundsen", "Nam Cực", "Vestfold"}
	lowerOK = map[string]bool{"Sơn Thần": true, "Hà Bá": true, "Thổ Địa": true}
	nameRe  = func() map[string]*regexp.Regexp {
		m := map[string]*regexp.Regexp{}
		for _, n := range properNames {
			body := "(?i:" + regexp.QuoteMeta(n) + ")"
			if lowerOK[n] {
				f, size := utf8.DecodeRuneInString(n)
				body = regexp.QuoteMeta(string(f)) + "(?i:" + regexp.QuoteMeta(n[size:]) + ")"
			}
			m[n] = regexp.MustCompile(`(?:^|[^\p{L}])(` + body + `)(?:[^\p{L}]|$)`)
		}
		return m
	}()
	moralising = []string{"lương tâm", "tội lỗi", "đáng đời", "trừng phạt", "ăn năn", "hối hận", "sai trái", "ác độc", "tội ác", "báo ứng", "quả báo", "hổ thẹn", "áy náy", "day dứt", "cắn rứt", "không đáng giá", "chẳng bù nổi"}
)

func checkText(r *report, where, old, cur string, c *card) {
	who := ""
	if c != nil {
		who = c.id
	}
	r.changed = append(r.changed, fmt.Sprintf("%s [%s]\n          - %s\n          + %s", where, who, old, cur))
	op, cp := placeholder.FindAllString(old, -1), placeholder.FindAllString(cur, -1)
	slices.Sort(op)
	slices.Sort(cp)
	if !slices.Equal(op, cp) {
		r.errf("%s: placeholders changed %v -> %v", where, op, cp)
	}
	if m := english.FindString(cur); m != "" && !strings.Contains(old, m) {
		r.errf("%s: English system word %q in player text", where, m)
	}
	if m := oldTone.FindString(cur); m != "" {
		r.errf("%s: old-style tone mark %q (write hòa, khỏe, thủy)", where, strings.TrimSpace(m))
	}
	for _, n := range properNames {
		for _, m := range nameRe[n].FindAllStringSubmatch(cur, -1) {
			if m[1] != n {
				r.errf("%s: proper name %q must be written %q", where, m[1], n)
			}
		}
	}
	if lo, lc := utf8.RuneCountInString(old), utf8.RuneCountInString(cur); lo >= 12 && (lc*10 < lo*5 || lc*10 > lo*18) {
		r.warnf("%s: length %d -> %d; keep about the same length (cards have little room)", where, lo, lc)
	}
	low, lowOld := strings.ToLower(cur), strings.ToLower(old)
	for _, w := range moralising {
		if strings.Contains(low, w) && !strings.Contains(lowOld, w) {
			r.warnf("%s: added %q, which judges the choice; narration stays neutral (ADR 0002)", where, w)
		}
	}
	if c != nil && c.sensitive {
		r.warnf("%s: sensitive card %s changed; a human should read it", where, c.id)
	}
	if c != nil && c.reviewed {
		r.warnf("%s: human-reviewed card %s changed; a human should glance at it", where, c.id)
	}
}

// i18n.ts: one `key: "value",` per line. Keys, their order and everything that is not a string value
// must stay; the fixed display names (stats, skills, risk) must not change at all.
var i18nLine = regexp.MustCompile(`^(\s*[A-Za-z0-9_]+:\s*)"((?:[^"\\]|\\.)*)"(.*)$`)

var fixedSections = []string{"stats", "skills", "risk", "legacy", "roles"}

func compareI18n(r *report, file, old, cur string) {
	ol, cl := strings.Split(old, "\n"), strings.Split(cur, "\n")
	if len(ol) != len(cl) {
		r.errf("%s: lines added or removed (%d -> %d); only string values may change", file, len(ol), len(cl))
		return
	}
	section := ""
	for i := range ol {
		if m := regexp.MustCompile(`^\s{2}([a-zA-Z]+):\s*\{`).FindStringSubmatch(cl[i]); m != nil {
			section = m[1]
		}
		if ol[i] == cl[i] {
			continue
		}
		where := fmt.Sprintf("%s:%d", file, i+1)
		mo, mc := i18nLine.FindStringSubmatch(ol[i]), i18nLine.FindStringSubmatch(cl[i])
		if mo == nil || mc == nil || mo[1] != mc[1] || mo[3] != mc[3] {
			r.errf("%s: only the string value may change", where)
			continue
		}
		if slices.Contains(fixedSections, section) {
			r.errf("%s: %s names are fixed display names (AGENTS.md); %q must stay", where, section, mo[2])
			continue
		}
		checkText(r, where, mo[2], mc[2], nil)
	}
}

// isVerdictFile reports whether p is a review verdict file (written by the review page and contentreview).
func isVerdictFile(p string) bool {
	return strings.HasPrefix(p, "content/reviews/") && strings.HasSuffix(p, ".yml") && !isLedgerFile(p)
}

// loadVerdicts reads every review verdict file of the working tree.
func loadVerdicts(root string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	dir := filepath.Join(root, "content", "reviews")
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if p == dir && os.IsNotExist(err) {
				return filepath.SkipDir
			}
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() || !isVerdictFile(filepath.ToSlash(rel)) {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var vs []struct{ Card, By, Verdict string }
		if err := yaml.Unmarshal(raw, &vs); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		for _, v := range vs {
			if out[v.Card] == nil {
				out[v.Card] = map[string]string{}
			}
			out[v.Card][v.By] = v.Verdict
		}
		return nil
	})
	return out, err
}

// statusBacked reports whether a card's new status matches its reviewers' verdicts: reviewed needs a human
// ok, draft a human or AI flag, checked an AI ok. The voice pass itself never changes a status.
func (r *report) statusBacked(card, status string) bool {
	v := r.verdicts[card]
	switch status {
	case "reviewed":
		return v["human"] == "ok"
	case "draft":
		return v["human"] == "flag" || v["ai"] == "flag"
	case "checked":
		return v["ai"] == "ok"
	}
	return false
}
