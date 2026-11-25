//go:build dev

package main

import (
	"log"
	"net/http"

	"cestlavie/server/internal/devreview"
)

// registerDev mounts the dev-only content review API. Only builds with -tags dev contain it.
func registerDev(mux *http.ServeMux, contentDir string) {
	devreview.Register(mux, contentDir)
	log.Printf("DEV BUILD: content review API on %s* (writes %s)", devreview.Prefix, contentDir)
}
