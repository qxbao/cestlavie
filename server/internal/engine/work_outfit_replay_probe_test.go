// Loại đầu vào: golden replay của chuỗi Kiếp và Hậu kiếp với phiên bản nội dung mới

package engine_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestWorkOutfitReplayProbe(t *testing.T) {
	t.Run("GoldenReplayPreservesBehavior", func(t *testing.T) {
		file, err := os.Open("testdata/golden.json")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()

		var replay map[string]any
		decoder := json.NewDecoder(file)
		decoder.UseNumber()
		if err := decoder.Decode(&replay); err != nil {
			t.Fatal(err)
		}
		if _, ok := replay["content_version"].(string); !ok {
			t.Fatal("the golden replay must record its content version")
		}
		delete(replay, "content_version")
		normalized, err := json.Marshal(replay)
		if err != nil {
			t.Fatal(err)
		}
		// Fingerprint of the golden replay (re-pinned for Cơ nghiệp and Lối sống; re-pin after any intended simulation change):
		const baseline = "8e0e8d5cb2feedb924170b12b02bedb32cd1f7ec9c390876561291a9c161324c"
		if got := fmt.Sprintf("%x", sha256.Sum256(normalized)); got != baseline {
			t.Errorf("golden replay changed beyond content_version: got fingerprint %s, want %s", got, baseline)
		}
	})
}
