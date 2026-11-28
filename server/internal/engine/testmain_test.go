package engine_test

import (
	"os"
	"testing"

	"cestlavie/server/content"
)

// Nearly every test builds its own sandbox of the shipped content; parse each YAML file once for the whole run.
func TestMain(m *testing.M) {
	content.ShareParsedYAML()
	os.Exit(m.Run())
}
