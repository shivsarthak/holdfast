package server_test

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

// rawClient disables Go's transparent decompression so the test can see the
// Content-Encoding header and body exactly as sent.
func rawGet(t *testing.T, h *testutil.Harness, path string) *http.Response {
	t.Helper()
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	req, err := http.NewRequest(http.MethodGet, h.URL(path), nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Accept-Encoding", "gzip")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	return resp
}

func TestJSONResponsesAreGzippedWhenAccepted(t *testing.T) {
	h := testutil.NewHarness(t)

	resp := rawGet(t, h, "/healthz")
	defer resp.Body.Close()
	if got := resp.Header.Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("JSON Content-Encoding = %q, want gzip", got)
	}
	reader, err := gzip.NewReader(resp.Body)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	var body map[string]string
	if err := json.NewDecoder(reader).Decode(&body); err != nil {
		t.Fatalf("decode gzipped body: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body = %v, want status ok", body)
	}

	// The embedded frontend (non-JSON) must pass through unencoded.
	page := rawGet(t, h, "/login")
	defer page.Body.Close()
	if got := page.Header.Get("Content-Encoding"); got != "" {
		t.Fatalf("frontend Content-Encoding = %q, want none", got)
	}
}

func TestJSONStaysPlainWithoutAcceptEncoding(t *testing.T) {
	h := testutil.NewHarness(t)
	client := &http.Client{Transport: &http.Transport{DisableCompression: true}}
	resp, err := client.Get(h.URL("/healthz"))
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if got := resp.Header.Get("Content-Encoding"); got != "" {
		t.Fatalf("Content-Encoding = %q, want none", got)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
}
