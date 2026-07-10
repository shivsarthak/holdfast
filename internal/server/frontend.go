package server

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	frontendassets "github.com/shivsarthak/holdfast/web"
)

func newFrontendHandler(assets fs.FS) http.Handler {
	return &frontendHandler{
		assets: assets,
		files:  http.FileServer(http.FS(assets)),
	}
}

type frontendHandler struct {
	assets fs.FS
	files  http.Handler
}

func (h *frontendHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.NotFound(w, r)
		return
	}
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	if info, err := fs.Stat(h.assets, name); err == nil && !info.IsDir() {
		if strings.HasPrefix(name, "_app/immutable/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		h.files.ServeHTTP(w, r)
		return
	}

	// Static SvelteKit output uses index.html as its fallback so browser-side
	// routing works when a User opens or refreshes a nested route directly.
	if _, err := fs.Stat(h.assets, "index.html"); err != nil {
		http.NotFound(w, r)
		return
	}
	request := r.Clone(r.Context())
	urlCopy := *r.URL
	urlCopy.Path = "/"
	urlCopy.RawPath = ""
	request.URL = &urlCopy
	h.files.ServeHTTP(w, request)
}

func embeddedFrontendHandler() http.Handler {
	return newFrontendHandler(frontendassets.FS())
}
