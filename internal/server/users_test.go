package server_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

type managedUserResponse struct {
	ID           string  `json:"id"`
	Username     string  `json:"username"`
	Role         string  `json:"role"`
	RootFolderID string  `json:"root_folder_id"`
	CreatedAt    string  `json:"created_at"`
	LastLoginAt  *string `json:"last_login_at"`
	UsedBytes    int64   `json:"used_bytes"`
}

func TestAdminCanCreateListAndDeleteUserWithPrivateRootFolder(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")

	resp := postJSON(t, h, "/api/users", `{"username":"alice","password":"alice password"}`, adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}

	var createPayload struct {
		User managedUserResponse `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createPayload); err != nil {
		t.Fatalf("decode create user response: %v", err)
	}
	created := createPayload.User
	if created.ID == "" || created.RootFolderID == "" || created.Username != "alice" || created.Role != "user" {
		t.Fatalf("created user = %#v, want alice user with root folder", created)
	}

	var rootCount int
	var rootName string
	if err := h.DB.QueryRow(`
SELECT COUNT(*), MIN(name)
FROM folders
WHERE user_id = ? AND parent_id IS NULL AND id = ?`,
		created.ID, created.RootFolderID,
	).Scan(&rootCount, &rootName); err != nil {
		t.Fatalf("query created user root folder: %v", err)
	}
	if rootCount != 1 || rootName != "" {
		t.Fatalf("root folder count/name = %d/%q, want 1/empty", rootCount, rootName)
	}

	rootPath := filepath.Join(h.DataDir, "files", created.ID)
	info, err := os.Stat(rootPath)
	if err != nil {
		t.Fatalf("stat root directory %s: %v", rootPath, err)
	}
	if !info.IsDir() {
		t.Fatalf("root path %s is not a directory", rootPath)
	}

	aliceCookie := loginUser(t, h, "alice", "alice password")
	resp = getWithCookie(t, h, "/api/folders/"+created.RootFolderID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("own root folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}

	resp = getWithCookie(t, h, "/api/users", adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list users status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var listPayload struct {
		Users []managedUserResponse `json:"users"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listPayload); err != nil {
		t.Fatalf("decode list users response: %v", err)
	}
	if !hasUser(listPayload.Users, "admin") || !hasUser(listPayload.Users, "alice") {
		t.Fatalf("listed users = %#v, want admin and alice", listPayload.Users)
	}

	resp = deleteWithCookie(t, h, "/api/users/"+created.ID, adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete user status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	var remainingUsers int
	if err := h.DB.QueryRow("SELECT COUNT(*) FROM users WHERE id = ?", created.ID).Scan(&remainingUsers); err != nil {
		t.Fatalf("query deleted user: %v", err)
	}
	if remainingUsers != 0 {
		t.Fatalf("remaining user rows = %d, want 0", remainingUsers)
	}
	var remainingRoots int
	if err := h.DB.QueryRow("SELECT COUNT(*) FROM folders WHERE user_id = ?", created.ID).Scan(&remainingRoots); err != nil {
		t.Fatalf("query deleted user folders: %v", err)
	}
	if remainingRoots != 0 {
		t.Fatalf("remaining folder rows = %d, want 0", remainingRoots)
	}
	var remainingSessions int
	if err := h.DB.QueryRow("SELECT COUNT(*) FROM sessions WHERE user_id = ?", created.ID).Scan(&remainingSessions); err != nil {
		t.Fatalf("query deleted user sessions: %v", err)
	}
	if remainingSessions != 0 {
		t.Fatalf("remaining session rows = %d, want 0", remainingSessions)
	}
	if _, err := os.Stat(rootPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted root directory stat error = %v, want not exists", err)
	}

	resp = postJSON(t, h, "/api/login", `{"username":"alice","password":"alice password"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("deleted user login status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestNonAdminUserIsForbiddenFromUserManagement(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	for _, req := range []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/api/users"},
		{method: http.MethodPost, path: "/api/users", body: `{"username":"mallory","password":"mallory password"}`},
		{method: http.MethodDelete, path: "/api/users/" + bob.ID},
	} {
		resp := requestWithCookie(t, h, req.method, req.path, req.body, bobCookie)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s %s as non-admin status = %d, want %d; body %s", req.method, req.path, resp.StatusCode, http.StatusForbidden, readBody(t, resp))
		}
	}
}

func TestUserCannotReferenceAnotherUsersRootFolder(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	resp := getWithCookie(t, h, "/api/folders/"+alice.RootFolderID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("alice own root status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}

	resp = getWithCookie(t, h, "/api/folders/"+bob.RootFolderID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("alice references bob root status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
}

func createUser(t *testing.T, h *testutil.Harness, adminCookie *http.Cookie, username, password string) managedUserResponse {
	t.Helper()
	resp := postJSON(t, h, "/api/users", `{"username":"`+username+`","password":"`+password+`"}`, adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create %s status = %d, want %d; body %s", username, resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var payload struct {
		User managedUserResponse `json:"user"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode create %s response: %v", username, err)
	}
	return payload.User
}

func loginUser(t *testing.T, h *testutil.Harness, username, password string) *http.Cookie {
	t.Helper()
	resp := postJSON(t, h, "/api/login", `{"username":"`+username+`","password":"`+password+`"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login %s status = %d, want %d; body %s", username, resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	return findCookie(t, resp, "holdfast_session")
}

func getWithCookie(t *testing.T, h *testutil.Harness, path string, cookie *http.Cookie) *http.Response {
	t.Helper()
	return requestWithCookie(t, h, http.MethodGet, path, "", cookie)
}

func deleteWithCookie(t *testing.T, h *testutil.Harness, path string, cookie *http.Cookie) *http.Response {
	t.Helper()
	return requestWithCookie(t, h, http.MethodDelete, path, "", cookie)
}

func requestWithCookie(t *testing.T, h *testutil.Harness, method, path, body string, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, h.URL(path), strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest %s %s: %v", method, path, err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := h.Client().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return resp
}

func hasUser(users []managedUserResponse, username string) bool {
	for _, user := range users {
		if user.Username == username && user.RootFolderID != "" {
			return true
		}
	}
	return false
}

func findUser(t *testing.T, users []managedUserResponse, username string) managedUserResponse {
	t.Helper()
	for _, user := range users {
		if user.Username == username {
			return user
		}
	}
	t.Fatalf("user %q not found in %#v", username, users)
	return managedUserResponse{}
}

func listUsers(t *testing.T, h *testutil.Harness, adminCookie *http.Cookie) []managedUserResponse {
	t.Helper()
	resp := getWithCookie(t, h, "/api/users", adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list users status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		Users []managedUserResponse `json:"users"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode list users: %v", err)
	}
	return payload.Users
}

// The admin user list carries per-user metadata: when the account was created,
// when it last signed in (null until it does), and how many bytes it stores.
func TestListUsersReportsCreatedLastLoginAndStorage(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")

	alice := createUser(t, h, adminCookie, "alice", "alice password")

	// Freshly created: a created timestamp, no login yet, and no stored bytes.
	before := findUser(t, listUsers(t, h, adminCookie), "alice")
	if before.CreatedAt == "" {
		t.Fatalf("alice created_at is empty, want a timestamp")
	}
	if before.LastLoginAt != nil {
		t.Fatalf("alice last_login_at = %v, want null before first login", *before.LastLoginAt)
	}
	if before.UsedBytes != 0 {
		t.Fatalf("alice used_bytes = %d, want 0", before.UsedBytes)
	}

	// After alice signs in, last_login_at is populated.
	loginUser(t, h, "alice", "alice password")
	afterLogin := findUser(t, listUsers(t, h, adminCookie), "alice")
	if afterLogin.LastLoginAt == nil || *afterLogin.LastLoginAt == "" {
		t.Fatalf("alice last_login_at = %v, want a timestamp after login", afterLogin.LastLoginAt)
	}

	// used_bytes reflects the sum of the user's stored files.
	if _, err := h.DB.Exec(`
INSERT INTO files (id, user_id, folder_id, name, size_bytes)
VALUES ('f1', ?, ?, 'a.bin', 1200), ('f2', ?, ?, 'b.bin', 300)`,
		alice.ID, alice.RootFolderID, alice.ID, alice.RootFolderID,
	); err != nil {
		t.Fatalf("insert files for alice: %v", err)
	}
	withStorage := findUser(t, listUsers(t, h, adminCookie), "alice")
	if withStorage.UsedBytes != 1500 {
		t.Fatalf("alice used_bytes = %d, want 1500", withStorage.UsedBytes)
	}
}
