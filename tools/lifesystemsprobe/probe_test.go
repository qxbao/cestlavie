// Loại đầu vào: nội dung mẫu đã commit trong content/ (Pursuit, Skill, Figure, biểu thức tỉ lệ), JSON schema trong content/schema, thư mục fixture hỏng cho contentlint
//
// Black-box probe for phase 3a (Life systems) through the contentlint command and the
// committed content/ tree. It assumes no file layout or field name beyond the GLOSSARY terms.
package lifesystemsprobe_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

const root = "../.."

func buildLint(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "contentlint")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./contentlint")
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build contentlint: %v\n%s", err, out)
	}
	return bin
}

func readTree(t *testing.T, dir string, keep func(path string) bool) string {
	t.Helper()
	var all strings.Builder
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !keep(p) {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		all.Write(b)
		all.WriteByte('\n')
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.ToLower(all.String())
}

func TestLifeSystemsContentProbe(t *testing.T) {
	bin := buildLint(t)
	contentDir := filepath.Join(root, "content")
	skills := []string{"scholarship", "commerce", "combat", "craft", "persuasion", "deception", "stealth", "spirituality"}

	t.Run("nội dung mẫu đã commit", func(t *testing.T) {
		if out, err := exec.Command(bin, contentDir).CombinedOutput(); err != nil {
			t.Fatalf("committed content must pass contentlint: %v\n%s", err, out)
		}
		sep := string(filepath.Separator)
		text := readTree(t, contentDir, func(p string) bool {
			return !strings.Contains(p, sep+"schema"+sep) && !strings.Contains(p, sep+"world"+sep)
		})
		if !strings.Contains(text, "pursuit") {
			t.Errorf("sample content defines no Pursuits")
		}
		used := 0
		for _, s := range skills {
			if strings.Contains(text, s) {
				used++
			}
		}
		if used < 2 {
			t.Errorf("sample content uses %d of the 8 Skills; minimal content must exercise Skill effects", used)
		}
		if !regexp.MustCompile(`figure|spouse|accomplice|patron`).MatchString(text) {
			t.Errorf("sample content has no Figure events")
		}
		for _, s := range []string{"heat", "renown", "power", "wealth"} {
			if !strings.Contains(text, s) {
				t.Errorf("sample content never touches %s", s)
			}
		}
	})

	t.Run("JSON schema", func(t *testing.T) {
		text := readTree(t, filepath.Join(contentDir, "schema"), func(p string) bool { return strings.HasSuffix(p, ".json") })
		for _, want := range []string{"pursuit", "figure"} {
			if !strings.Contains(text, want) {
				t.Errorf("content/schema does not describe %ss", want)
			}
		}
		for _, s := range skills {
			if !strings.Contains(text, s) {
				t.Errorf("content/schema does not know the Skill %s (Skill effects must be schema-checked)", s)
			}
		}
		if !regexp.MustCompile(`odds|risk|chance`).MatchString(text) {
			t.Errorf("content/schema describes no outcome odds expression")
		}
	})

	t.Run("thư mục fixture hỏng cho contentlint", func(t *testing.T) {
		// Phases 1–2 shipped 6 bad fixtures; phase 3a adds one per new kind of error
		// (Pursuit, Skill effect, Figure event, outcome odds expression).
		dir := filepath.Join("..", "contentlint", "testdata")
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		failing := 0
		reports := map[string]bool{}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			out, err := exec.Command(bin, filepath.Join(dir, e.Name())).CombinedOutput()
			if err != nil {
				failing++
				reports[string(out)] = true
			}
		}
		if failing < 10 {
			t.Errorf("contentlint must reject at least 10 bad fixtures (6 earlier + Pursuit, Skill effect, Figure event, odds expression); got %d", failing)
		}
		if len(reports) < failing {
			t.Errorf("two bad fixtures produce the same report; each must exercise a different error")
		}
	})
}
