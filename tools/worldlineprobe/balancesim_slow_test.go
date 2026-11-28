//go:build balance

// Loại đầu vào: báo cáo in ra của lệnh tools/balancesim trên content/ đã commit (tần suất rút từng kịch bản của Thế tuyến, số Linh hồn đi tới Ngày tận thế Tam giới)

package worldlineprobe_test

// Black-box probe for phase 5b: "balancesim reports how often each scenario is drawn and how many
// Souls reach the End". It runs the balancesim command and reads its printed report only: every
// scenario id found in content/ must appear on a line with a number, and some line about the End
// of the Three Worlds (or the Kalpa turn) must carry a number.

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	number  = regexp.MustCompile(`\d`)
	endLine = regexp.MustCompile(`(?i)end of the three worlds|\bthe end\b|reach(ed)? the end|\bend\b.*souls?|souls?.*\bend\b|kalpa`)
)

func TestWorldLineBalancesimProbe(t *testing.T) {
	ss := findScenarios(loadTree(t, filepath.Join(root, "content")))
	if len(ss) == 0 {
		t.Fatal("content/ holds no scenario")
	}
	cmd := exec.Command("go", "run", "./balancesim", "-n", "1000", "../content")
	cmd.Dir = ".."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("balancesim: %v\n%s", err, out)
	}
	lines := strings.Split(string(out), "\n")
	has := func(ok func(string) bool) bool {
		for _, l := range lines {
			if ok(l) && number.MatchString(l) {
				return true
			}
		}
		return false
	}

	t.Run("tần suất rút từng kịch bản của Thế tuyến", func(t *testing.T) {
		for _, s := range ss {
			id := regexp.MustCompile(`(^|[^\w])` + regexp.QuoteMeta(s.id) + `([^\w]|$)`)
			if !has(id.MatchString) {
				t.Errorf("balancesim does not report how often scenario %q is drawn", s.id)
			}
		}
	})

	t.Run("số Linh hồn đi tới Ngày tận thế Tam giới", func(t *testing.T) {
		if !has(endLine.MatchString) {
			t.Fatalf("balancesim reports no count of Souls reaching the End of the Three Worlds:\n%s", out)
		}
	})
}
