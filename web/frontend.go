// Package frontend exposes the SvelteKit production build for embedding in the
// Holdfast binary. Run `make build` to populate build/ before compiling a release.
package frontend

import (
	"embed"
	"io/fs"
)

// assets always contains build/.gitkeep so ordinary Go development does not
// require Node. Release builds replace the rest of build/ with SvelteKit's
// static output before the Go compiler embeds it.
//
//go:embed all:build
var assets embed.FS

// FS returns the embedded frontend with build/ removed from its paths.
func FS() fs.FS {
	frontend, err := fs.Sub(assets, "build")
	if err != nil {
		panic(err)
	}
	return frontend
}
