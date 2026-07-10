package server_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

func TestHealthz(t *testing.T) {
	h := testutil.NewHarness(t)

	resp, err := h.Client().Get(h.URL("/healthz"))
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("body = %q", string(body))
	}
}

func TestForwardedHeadersSetRequestOrigin(t *testing.T) {
	h := testutil.NewHarness(t)
	h.App.Handle("GET /origin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s %s %t", r.URL.Scheme, r.Host, h.App.ExternalBaseURL(r), h.App.IsSecureRequest(r))
	}))

	req, err := http.NewRequest(http.MethodGet, h.URL("/origin"), nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "holdfast.example")

	resp, err := h.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /origin: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got, want := string(body), "https holdfast.example https://holdfast.example true"; got != want {
		t.Fatalf("origin = %q, want %q", got, want)
	}
}

func TestConfiguredPublicBaseURLWinsOverForwardedOrigin(t *testing.T) {
	h := testutil.NewHarness(t, testutil.WithPublicBaseURL("https://configured.example/app"))
	h.App.Handle("GET /base-url", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %t", h.App.ExternalBaseURL(r), h.App.ShouldUseSecureCookies(r))
	}))

	req, err := http.NewRequest(http.MethodGet, h.URL("/base-url"), nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("X-Forwarded-Proto", "https")
	req.Header.Set("X-Forwarded-Host", "proxy.example")

	resp, err := h.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /base-url: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got, want := string(body), "https://configured.example/app true"; got != want {
		t.Fatalf("base url = %q, want %q", got, want)
	}
}
