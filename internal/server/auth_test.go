package server_test

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
	"golang.org/x/crypto/argon2"
)

func TestBootstrapCreatesExactlyOneAdmin(t *testing.T) {
	h := testutil.NewHarness(t)

	resp := postJSON(t, h, "/api/bootstrap", `{"username":"admin","password":"correct horse battery staple"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("bootstrap status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}

	var userCount int
	var role string
	var passwordHash string
	if err := h.DB.QueryRow(`
SELECT COUNT(*), MIN(role), MIN(password_hash)
FROM users
WHERE username_normalized = 'admin'`).Scan(&userCount, &role, &passwordHash); err != nil {
		t.Fatalf("query admin: %v", err)
	}
	if userCount != 1 {
		t.Fatalf("admin user count = %d, want 1", userCount)
	}
	if role != "admin" {
		t.Fatalf("role = %q, want admin", role)
	}
	if passwordHash == "correct horse battery staple" || !strings.HasPrefix(passwordHash, "$argon2id$") {
		t.Fatalf("password hash = %q, want Argon2id hash and not plaintext", passwordHash)
	}
	assertStandardArgon2idHash(t, passwordHash, "correct horse battery staple")

	resp = postJSON(t, h, "/api/bootstrap", `{"username":"second","password":"password"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("second bootstrap status = %d, want %d", resp.StatusCode, http.StatusConflict)
	}

	if err := h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&userCount); err != nil {
		t.Fatalf("query admin count: %v", err)
	}
	if userCount != 1 {
		t.Fatalf("admin count after rejected bootstrap = %d, want 1", userCount)
	}
}

func assertStandardArgon2idHash(t *testing.T, encodedHash, password string) {
	t.Helper()
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		t.Fatalf("password hash has %d fields, want 6", len(parts))
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		t.Fatalf("decode password salt: %v", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		t.Fatalf("decode password hash: %v", err)
	}
	got := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
	if !bytes.Equal(got, want) {
		t.Fatal("stored password hash is not standard Argon2id output")
	}
}

func TestLoginSetsSecureHttpOnlySessionCookieAndRejectsWrongCredentials(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)

	resp := postJSON(t, h, "/api/login", `{"username":"admin","password":"wrong"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong login status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}

	resp = postJSON(t, h, "/api/login", `{"username":"admin","password":"correct horse battery staple"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}

	cookie := findCookie(t, resp, "holdfast_session")
	if !cookie.HttpOnly {
		t.Fatalf("session cookie HttpOnly = false, want true")
	}
	if !cookie.Secure {
		t.Fatalf("session cookie Secure = false, want true")
	}
	if cookie.Path != "/" {
		t.Fatalf("session cookie Path = %q, want /", cookie.Path)
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("session cookie SameSite = %v, want Lax", cookie.SameSite)
	}
	if cookie.Value == "" {
		t.Fatalf("session cookie value is empty")
	}

	var storedTokenHash string
	if err := h.DB.QueryRow("SELECT token_hash FROM sessions").Scan(&storedTokenHash); err != nil {
		t.Fatalf("query session token hash: %v", err)
	}
	if storedTokenHash == cookie.Value {
		t.Fatalf("session token stored in plaintext")
	}
}

func TestAuthenticatedSessionEndpointRequiresValidSessionAndLogoutInvalidatesIt(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)

	resp, err := h.Client().Get(h.URL("/api/session"))
	if err != nil {
		t.Fatalf("GET /api/session without cookie: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated session status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}

	loginResp := postJSON(t, h, "/api/login", `{"username":"admin","password":"correct horse battery staple"}`, nil)
	defer loginResp.Body.Close()
	sessionCookie := findCookie(t, loginResp, "holdfast_session")

	req, err := http.NewRequest(http.MethodGet, h.URL("/api/session"), nil)
	if err != nil {
		t.Fatalf("NewRequest /api/session: %v", err)
	}
	req.AddCookie(sessionCookie)
	resp, err = h.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /api/session with cookie: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authenticated session status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}

	var payload struct {
		User struct {
			Username string `json:"username"`
			Role     string `json:"role"`
		} `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode session response: %v", err)
	}
	if payload.User.Username != "admin" || payload.User.Role != "admin" {
		t.Fatalf("session user = %#v, want admin user", payload.User)
	}

	logoutResp := postJSON(t, h, "/api/logout", `{}`, sessionCookie)
	defer logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status = %d, want %d", logoutResp.StatusCode, http.StatusNoContent)
	}

	req, err = http.NewRequest(http.MethodGet, h.URL("/api/session"), nil)
	if err != nil {
		t.Fatalf("NewRequest /api/session after logout: %v", err)
	}
	req.AddCookie(sessionCookie)
	resp, err = h.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /api/session after logout: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("session status after logout = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}

	var revokedAt sql.NullString
	if err := h.DB.QueryRow("SELECT revoked_at FROM sessions").Scan(&revokedAt); err != nil {
		t.Fatalf("query revoked session: %v", err)
	}
	if !revokedAt.Valid || revokedAt.String == "" {
		t.Fatalf("session revoked_at = %v, want timestamp", revokedAt)
	}
}

func TestBootstrapStatusReflectsWhetherAdminExists(t *testing.T) {
	h := testutil.NewHarness(t)

	resp, err := h.Client().Get(h.URL("/api/bootstrap"))
	if err != nil {
		t.Fatalf("GET /api/bootstrap on empty install: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bootstrap status code = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var status struct {
		Required bool `json:"required"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("decode bootstrap status: %v", err)
	}
	if !status.Required {
		t.Fatalf("bootstrap required on empty install = false, want true")
	}

	bootstrapAdmin(t, h)

	resp, err = h.Client().Get(h.URL("/api/bootstrap"))
	if err != nil {
		t.Fatalf("GET /api/bootstrap after bootstrap: %v", err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("decode bootstrap status after bootstrap: %v", err)
	}
	if status.Required {
		t.Fatalf("bootstrap required after admin exists = true, want false")
	}
}

func TestNoAnonymousRegistrationEndpoint(t *testing.T) {
	h := testutil.NewHarness(t)

	resp := postJSON(t, h, "/api/register", `{"username":"user","password":"password"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("POST /api/register status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}

	resp = postJSON(t, h, "/api/users", `{"username":"user","password":"password"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("POST /api/users without session status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func bootstrapAdmin(t *testing.T, h *testutil.Harness) {
	t.Helper()
	resp := postJSON(t, h, "/api/bootstrap", `{"username":"admin","password":"correct horse battery staple"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("bootstrap status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
}

func postJSON(t *testing.T, h *testutil.Harness, path string, body string, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, h.URL(path), strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := h.Client().Do(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	return resp
}

func findCookie(t *testing.T, resp *http.Response, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range resp.Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("missing %s cookie in %v", name, resp.Cookies())
	return nil
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(body)
}
