package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestFrontendHandlerServesAssetsAndSPAFallback(t *testing.T) {
	handler := newFrontendHandler(fstest.MapFS{
		"index.html":                   {Data: []byte("<!doctype html><title>Holdfast</title>")},
		"_app/immutable/app.abc123.js": {Data: []byte("console.log('holdfast')")},
		"robots.txt":                   {Data: []byte("User-agent: *")},
	})

	tests := []struct {
		name       string
		path       string
		wantBody   string
		wantCache  string
		wantStatus int
	}{
		{name: "root", path: "/", wantBody: "<title>Holdfast</title>", wantStatus: http.StatusOK},
		{name: "nested SPA route", path: "/share/example-token", wantBody: "<title>Holdfast</title>", wantStatus: http.StatusOK},
		{name: "static file", path: "/robots.txt", wantBody: "User-agent: *", wantStatus: http.StatusOK},
		{name: "immutable asset", path: "/_app/immutable/app.abc123.js", wantBody: "console.log('holdfast')", wantCache: "public, max-age=31536000, immutable", wantStatus: http.StatusOK},
		{name: "unknown API", path: "/api/does-not-exist", wantBody: "404 page not found", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tt.path, nil)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			result := response.Result()
			defer result.Body.Close()
			body, err := io.ReadAll(result.Body)
			if err != nil {
				t.Fatalf("read response: %v", err)
			}
			if result.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", result.StatusCode, tt.wantStatus)
			}
			if got := string(body); !strings.Contains(got, tt.wantBody) {
				t.Fatalf("body = %q, want it to contain %q", got, tt.wantBody)
			}
			if got := result.Header.Get("Cache-Control"); got != tt.wantCache {
				t.Fatalf("Cache-Control = %q, want %q", got, tt.wantCache)
			}
		})
	}
}

func TestFrontendHandlerRejectsNonGETRequests(t *testing.T) {
	handler := newFrontendHandler(fstest.MapFS{
		"index.html": {Data: []byte("frontend")},
	})
	request := httptest.NewRequest(http.MethodPost, "/login", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
