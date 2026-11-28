package main

import (
	"os"
	"testing"

	"cestlavie/server/content"
)

// Every fixture lints a whole content tree of which one file differs; parse each unchanged file once.
func TestMain(m *testing.M) {
	content.ShareParsedYAML()
	os.Exit(m.Run())
}
