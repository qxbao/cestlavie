package engine

import (
	_ "embed"
	"strings"
)

// goldenFingerprint is the SHA-256 of the golden replay (testdata/golden.json), re-pinned by `make golden` whenever
// the engine's behavior changes on purpose.
//
//go:embed testdata/golden.sha256
var goldenFingerprint string

// RulesFingerprint names the engine's behavior: it changes whenever the golden replay does. The RPC layer adds it
// to the content version a Soul is saved on, so an engine change that alters how a log replays moves the saved
// Souls to the new rules like a content change does (ADR 0018).
func RulesFingerprint() string {
	f := strings.TrimSpace(goldenFingerprint)
	return f[:min(12, len(f))]
}
