// Loại đầu vào: ghi chú nháp, ghi chú đã kiểm tra, ghi chú đã duyệt, ghi chú nhạy cảm, từ hệ thống tiếng Anh, dấu thanh kiểu cũ, tên riêng, chỗ giữ chỗ, dữ kiện tiếng Anh, nguồn tiếng Anh, trạng thái ghi chú, sổ theo dõi ghi chú, phạm vi ghi chú trong skill, hiệu năng đầu vào lớn

package main_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const historyBrief = "content/briefs/usa/1945-1975.yml"

const historyFact = "The 1944 GI Bill helped eligible veterans pay for education."
const historySource = "National Archives, Servicemen's Readjustment Act."
const historyNote = "Luật năm 1944 hỗ trợ cựu binh đủ điều kiện trả học phí."
const historyEdit = "Theo luật năm 1944, cựu binh đủ điều kiện được hỗ trợ học phí."

func TestPhase93HistoryPolish(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "polishcheck.exe")
	phase93Command(t, ".", "go", "build", "-o", binary, ".")
	phase93Command(t, dir, "git", "init", "-q")
	phase93Write(t, dir, "web/src/i18n.ts", "export const vi = {};\n")
	brief := "facts:\n" +
		phase93Fact("history-usa-1945-1975-01", "draft", false, historyNote) +
		phase93Fact("history-usa-1945-1975-02", "reviewed", false, "Một số gia đình mua nhà nhờ khoản vay được bảo lãnh.") +
		phase93Fact("history-usa-1945-1975-03", "reviewed", true, "Nhiều cựu binh da đen bị các bên cho vay phân biệt đối xử.") +
		phase93Fact("history-usa-1945-1975-04", "checked", false, "Cựu binh có thể dùng khoản hỗ trợ để học nghề.")
	phase93Write(t, dir, historyBrief, brief)
	phase93Commit(t, dir)

	for _, tc := range []struct {
		name, before, after string
		allowed             bool
	}{
		{"DraftNote", historyNote, historyEdit, true},
		{"CheckedNote", "dùng khoản hỗ trợ để học nghề", "xin hỗ trợ học nghề", true},
		{"ReviewedNote", "Một số gia đình mua nhà", "Có gia đình mua được nhà", true},
		{"SensitiveNote", "bị các bên cho vay phân biệt đối xử", "gặp nạn phân biệt đối xử khi đi vay", true},
		{"EnglishSystemWord", historyNote, "Cựu binh không biết mức Heat của mình.", false},
		{"OldStyleToneMark", historyNote, "Khi hoà bình trở lại, cựu binh được hỗ trợ học phí.", false},
		{"ProperName", historyNote, "Người ta kể chuyện ấy ở Uổng tử thành.", false},
		{"Placeholder", historyNote, "Luật hỗ trợ cựu binh {name} trả học phí.", false},
		{"EnglishFact", historyFact, "The 1944 GI Bill helped eligible veterans buy houses.", false},
		{"EnglishSource", historySource, "National Archives, Federal-Aid Highway Act.", false},
		{"ReviewStatus", "status: draft", "status: reviewed", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() { phase93Write(t, dir, historyBrief, brief) })
			phase93Write(t, dir, historyBrief, strings.Replace(brief, tc.before, tc.after, 1))
			cmd := exec.CommandContext(t.Context(), binary, "-root", dir)
			out, err := cmd.CombinedOutput()
			if tc.allowed {
				if err != nil {
					t.Fatalf("wording-only edit failed: %v\n%s", err, out)
				}
				return
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				t.Fatalf("expected a guardrail rejection, got %v\n%s", err, out)
			}
		})
	}

	t.Run("NoteLedger", func(t *testing.T) {
		todo := func() string { return phase93Command(t, dir, binary, "-root", dir, "-todo", historyBrief) }
		const first = "history-usa-1945-1975-01"
		if got := todo(); !strings.Contains(got, first) {
			t.Errorf("the new note is missing from the to-do list:\n%s", got)
		}
		phase93Command(t, dir, binary, "-root", dir, "-record", historyBrief)
		if got := todo(); strings.Contains(got, first) {
			t.Errorf("the recorded note is still due:\n%s", got)
		}
		withoutOriginalSource := strings.Replace(brief, historySource, "National Archives, GI Bill records.", 1)
		withEditedFact := strings.Replace(withoutOriginalSource, historyFact, "The GI Bill was enacted in 1944.", 1)
		phase93Write(t, dir, historyBrief, withEditedFact)
		if got := todo(); strings.Contains(got, first) {
			t.Errorf("an edit to the source and English fact changed the note's ledger entry:\n%s", got)
		}
		phase93Write(t, dir, historyBrief, strings.Replace(withEditedFact, historyNote, historyEdit, 1))
		if got := todo(); !strings.Contains(got, first) || strings.Contains(got, "history-usa-1945-1975-02") {
			t.Errorf("only the edited note should be due again:\n%s", got)
		}
	})

	t.Run("VoicePolishSkillScope", func(t *testing.T) {
		doc, err := os.ReadFile("../../.agents/skills/vi-voice-polish/SKILL.md")
		if err != nil {
			t.Fatal(err)
		}
		prose := strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(string(doc), "`", ""))), " ")
		textField := regexp.MustCompile(`note\.text|\b(?:text.{0,40}note|note.{0,40}text)\b`)
		if !strings.Contains(prose, "content/briefs") || !textField.MatchString(prose) {
			t.Error("the voice-polish skill must identify the history note text in content/briefs as editable")
		}
	})

	t.Run("PerfLargeBrief", func(t *testing.T) {
		phase93LargeBrief(t, binary)
	})
}

func phase93LargeBrief(t *testing.T, binary string) {
	t.Helper()
	var briefs, cards strings.Builder
	briefs.WriteString("facts:\n")
	for i := range 6000 {
		fmt.Fprint(&briefs, phase93Fact(fmt.Sprintf("history-usa-1945-1975-%04d", i), "draft", false, historyNote))
		fmt.Fprintf(&cards, "- id: new_law_%04d\n  status: draft\n  title: Một đạo luật được ban hành\n  text: %s\n  when: age >= 18\n  outcomes:\n    - weight: 1\n      text: Người trong xóm bàn tán về những thay đổi sắp tới.\n", i, historyNote)
	}
	measure := func(rel, base string) time.Duration {
		dir := t.TempDir()
		phase93Command(t, dir, "git", "init", "-q")
		phase93Write(t, dir, "web/src/i18n.ts", "export const vi = {};\n")
		phase93Write(t, dir, rel, base)
		phase93Commit(t, dir)
		phase93Write(t, dir, rel, strings.Replace(base, historyNote, historyEdit, 1))
		var elapsed [3]time.Duration
		for i := range elapsed {
			start := time.Now()
			phase93Command(t, dir, binary, "-root", dir)
			elapsed[i] = time.Since(start)
		}
		slices.Sort(elapsed[:])
		return elapsed[1]
	}
	baseline := measure("content/events/usa.yml", cards.String())
	notes := measure(historyBrief, briefs.String())
	if notes > 3*baseline {
		t.Errorf("large brief took %s, event guardrail baseline %s (limit 3×)", notes, baseline)
	}
}

func phase93Fact(id, status string, sensitive bool, note string) string {
	return fmt.Sprintf("  - text: %q\n    source: %q\n    note:\n      id: %s\n      status: %s\n      sensitive: %t\n      text: %q\n",
		historyFact, historySource, id, status, sensitive, note)
}

func phase93Write(t *testing.T, dir, rel, text string) {
	t.Helper()
	file := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func phase93Commit(t *testing.T, dir string) {
	t.Helper()
	phase93Command(t, dir, "git", "-c", "core.autocrlf=false", "add", ".")
	phase93Command(t, dir, "git", "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "Fixture")
}

func phase93Command(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}
