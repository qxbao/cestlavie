//go:build balance

// Loại đầu vào: báo cáo in ra của lệnh tools/balancesim trên content/ đã commit (tỉ lệ tái sinh vào dòng dõi của chính mình, tỉ lệ gặp Linh hồn quen)

package cyclesoulsprobe_test

// Black-box probe for phase 5a: the criterion "rebirth into one's own lineage and meeting a familiar
// Soul happen rarely (rate reported by balancesim)". It runs the balancesim command and reads its
// printed report only; the wording of the report lines is not assumed beyond naming the two
// events in English (lineage rebirth, familiar Soul). A rate printed as a percentage must be rare
// (at most 10%).

import (
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	lineageLine  = regexp.MustCompile(`(?i)((rebirth|reborn).*(lineage|descendant|bloodline|family))|((lineage|descendant|bloodline|family).*(rebirth|reborn))`)
	familiarLine = regexp.MustCompile(`(?i)familiar`)
	percent      = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*%`)
)

func TestCycleSoulsBalancesimProbe(t *testing.T) {
	cmd := exec.Command("go", "run", "./balancesim", "-n", "1000", "../content")
	cmd.Dir = ".."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("balancesim: %v\n%s", err, out)
	}
	lines := strings.Split(string(out), "\n")

	for _, k := range []struct {
		name string
		re   *regexp.Regexp
	}{
		{"tỉ lệ tái sinh vào dòng dõi của chính mình", lineageLine},
		{"tỉ lệ gặp Linh hồn quen", familiarLine},
	} {
		t.Run(k.name, func(t *testing.T) {
			var hits []string
			for _, l := range lines {
				if k.re.MatchString(l) {
					hits = append(hits, l)
				}
			}
			if len(hits) == 0 {
				t.Fatalf("balancesim reports no line matching %s:\n%s", k.re, out)
			}
			for _, l := range hits {
				for _, m := range percent.FindAllStringSubmatch(l, -1) {
					if v, _ := strconv.ParseFloat(m[1], 64); v > 10 {
						t.Errorf("not rare: %q (want at most 10%%)", strings.TrimSpace(l))
					}
				}
			}
		})
	}
}
