package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeBucket lays out a minimal content directory: one brief and two cards, one of them in the bucket.
func writeBucket(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{
		"briefs/vietnam_north/1945-1975.yml": "facts:\n  - { text: Fact one., source: Source one }\n",
		"events/a.yml": "- id: in_bucket\n  status: draft\n  brief: vietnam_north/1945-1975\n  title: Tiêu đề\n  text: Nội dung thẻ.\n" +
			"  weight: 1\n  choices:\n    - id: go\n      label: Đi tiếp\n      outcomes:\n        - { weight: 1, text: Bạn đi tiếp. }\n" +
			"- id: elsewhere\n  status: draft\n  title: Thẻ khác\n  text: Không thuộc nhóm.\n  weight: 1\n  outcomes:\n    - { weight: 1, text: Xong. }\n",
	} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestPrintAndRecord(t *testing.T) {
	dir := writeBucket(t)
	bucket := "vietnam_north/1945-1975"

	var out bytes.Buffer
	if err := run([]string{"print", dir, bucket}, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"Fact one. [Source one]", "## cards (1)", "### in_bucket", "text: Nội dung thẻ.", "label: Đi tiếp", "text: Bạn đi tiếp."} {
		if !strings.Contains(got, want) {
			t.Errorf("print output misses %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "elsewhere") {
		t.Errorf("print output holds a card of another bucket:\n%s", got)
	}

	out.Reset()
	if err := run([]string{"record", dir, bucket, "in_bucket", "flag", "Năm", "sai"}, &out); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "reviews", "vietnam_north", "1945-1975.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"card: in_bucket", "by: ai", "verdict: flag", "note: Năm sai"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("review file misses %q:\n%s", want, raw)
		}
	}
	if err := run([]string{"record", dir, bucket, "in_bucket", "flag"}, &out); err == nil {
		t.Error("a flag without a note must be refused")
	}
}
