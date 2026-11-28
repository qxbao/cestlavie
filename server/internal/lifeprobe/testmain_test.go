package lifeprobe_test

import (
	"os"
	"testing"

	"cestlavie/server/content"
)

// The probes load the shipped content several times; parse each YAML file once for the whole run.
func TestMain(m *testing.M) {
	content.ShareParsedYAML()
	os.Exit(m.Run())
}
