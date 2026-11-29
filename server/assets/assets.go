// Package assets holds the content and the built web app that `make assets` copies into this directory, so the
// server binary runs alone. A checkout without a build holds only placeholders; the server then needs CONTENT_DIR
// (and WEB_DIR to serve the web app) pointing at a directory on disk.
package assets

import (
	"embed"
	"io/fs"
)

// The all: prefix keeps the .gitkeep placeholders embeddable, so go build works before any assets are copied.
//
//go:embed all:content all:web
var files embed.FS

// Content returns the embedded content/ tree, or false when this binary was built without it.
func Content() (fs.FS, bool) { return sub("content", "life.yml") }

// Web returns the embedded web build, or false when this binary was built without it.
func Web() (fs.FS, bool) { return sub("web", "index.html") }

func sub(dir, marker string) (fs.FS, bool) {
	f, err := fs.Sub(files, dir)
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(f, marker); err != nil {
		return nil, false
	}
	return f, true
}
