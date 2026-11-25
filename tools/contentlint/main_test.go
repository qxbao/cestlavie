package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLint(t *testing.T) {
	cases := []struct {
		name    string
		dir     string
		wantErr string // empty = must be clean
	}{
		{"sample content is clean", "../../content", ""},
		{"broken reference", "testdata/broken-ref", "broken reference then=\"does_not_exist\""},
		{"expression syntax error", "testdata/bad-expr", "when expression"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			err := Lint(tc.dir, &out)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("must be clean, got: %v\n%s", err, out.String())
				}
				return
			}
			if err == nil {
				t.Fatalf("must report an error containing %q, but was clean", tc.wantErr)
			}
			if !strings.Contains(out.String(), tc.wantErr) {
				t.Fatalf("%q missing from the report:\n%s", tc.wantErr, out.String())
			}
		})
	}
}
