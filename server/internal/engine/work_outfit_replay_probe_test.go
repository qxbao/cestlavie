// Loại đầu vào: golden replay của chuỗi Kiếp và Hậu kiếp với phiên bản nội dung mới

package engine_test

import (
	"os"
	"strings"
	"testing"
)

func TestWorkOutfitReplayProbe(t *testing.T) {
	t.Run("GoldenReplayPreservesBehavior", func(t *testing.T) {
		raw, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatal(err)
		}
		// The fingerprint is written with the golden file by `make golden`; re-pin after any intended simulation change.
		want, err := os.ReadFile(goldenFingerprintPath)
		if err != nil {
			t.Fatalf("golden fingerprint missing (run make golden): %v", err)
		}
		if got, want := goldenFingerprint(t, raw), strings.TrimSpace(string(want)); got != want {
			t.Errorf("golden replay changed beyond content_version: got fingerprint %s, want %s (run make golden)", got, want)
		}
	})
}
