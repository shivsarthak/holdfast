package server_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/shivsarthak/holdfast/internal/config"
	"github.com/shivsarthak/holdfast/internal/db"
	"github.com/shivsarthak/holdfast/internal/server"
	"github.com/shivsarthak/holdfast/internal/testutil"
)

type reconcileResponse struct {
	Reconcile server.ReconcileReport `json:"reconcile"`
}

func TestReconcileDirectlyHealsDiskDriftAndSkipsUnchangedFiles(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	unchangedID := uploadCompleteFile(t, h, alice.RootFolderID, "unchanged.txt", []byte("same bytes"), aliceCookie)
	modifiedID := uploadCompleteFile(t, h, alice.RootFolderID, "modified.txt", []byte("old bytes"), aliceCookie)
	removedID := uploadCompleteFile(t, h, alice.RootFolderID, "removed.txt", []byte("remove me"), aliceCookie)

	aliceRoot := filepath.Join(h.DataDir, "files", alice.ID)
	modifiedPath := filepath.Join(aliceRoot, "modified.txt")
	modifiedBytes := []byte("new bytes with a different size")
	if err := os.WriteFile(modifiedPath, modifiedBytes, 0o640); err != nil {
		t.Fatalf("modify disk file: %v", err)
	}
	if err := os.Remove(filepath.Join(aliceRoot, "removed.txt")); err != nil {
		t.Fatalf("remove disk file: %v", err)
	}
	addedBytes := []byte("added outside the app")
	if err := os.WriteFile(filepath.Join(aliceRoot, "added.txt"), addedBytes, 0o640); err != nil {
		t.Fatalf("add disk file: %v", err)
	}

	report, err := h.App.Reconcile(context.Background())
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if report.FilesAdded != 1 || report.FilesModified != 1 || report.FilesRemoved != 1 {
		t.Fatalf("report = %#v, want one added, modified, and removed File", report)
	}
	if report.FilesSkipped != 1 {
		t.Fatalf("FilesSkipped = %d, want 1 unchanged File skipped", report.FilesSkipped)
	}
	if report.FilesHashed < 2 {
		t.Fatalf("FilesHashed = %d, want at least added + modified Files hashed", report.FilesHashed)
	}

	assertDBFile(t, h.DB, alice.ID, "added.txt", int64(len(addedBytes)), false)
	assertDBFile(t, h.DB, alice.ID, "modified.txt", int64(len(modifiedBytes)), false)
	assertDBFile(t, h.DB, alice.ID, "removed.txt", int64(len("remove me")), true)
	assertDownloadBytes(t, h, "/api/files/"+modifiedID+"/download", aliceCookie, modifiedBytes)
	if files := listFolderFiles(t, h, alice.RootFolderID, aliceCookie); !hasListedFile(files, unchangedID, "unchanged.txt", int64(len("same bytes"))) || !hasListedFile(files, modifiedID, "modified.txt", int64(len(modifiedBytes))) || hasListedFile(files, removedID, "removed.txt", int64(len("remove me"))) {
		t.Fatalf("files after reconcile = %#v", files)
	}

	hashCalls := 0
	h.App.SetReconcileHasher(func(string) (string, error) {
		hashCalls++
		return "", os.ErrInvalid
	})
	report, err = h.App.Reconcile(context.Background())
	if err != nil {
		t.Fatalf("Reconcile unchanged files: %v", err)
	}
	if hashCalls != 0 {
		t.Fatalf("hashCalls = %d, want 0 for unchanged size+mtime", hashCalls)
	}
	if report.FilesSkipped != 3 {
		t.Fatalf("FilesSkipped = %d, want 3 active Files skipped", report.FilesSkipped)
	}

	unchangedPath := filepath.Join(aliceRoot, "unchanged.txt")
	newMtime := time.Now().Add(2 * time.Hour)
	if err := os.Chtimes(unchangedPath, newMtime, newMtime); err != nil {
		t.Fatalf("touch unchanged file: %v", err)
	}
	unchangedHash := sha256Hex(t, unchangedPath)
	hashCalls = 0
	h.App.SetReconcileHasher(func(path string) (string, error) {
		hashCalls++
		if path != unchangedPath {
			t.Fatalf("hashed path = %s, want only %s", path, unchangedPath)
		}
		return unchangedHash, nil
	})
	report, err = h.App.Reconcile(context.Background())
	if err != nil {
		t.Fatalf("Reconcile touched file: %v", err)
	}
	if hashCalls != 1 || report.FilesHashed != 1 || report.FilesModified != 0 || report.MetadataRefreshed != 1 {
		t.Fatalf("touch report = %#v, hashCalls = %d; want hash-only metadata refresh", report, hashCalls)
	}
}

func TestAdminEndpointTriggersReconcileOnDemand(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	if err := os.WriteFile(filepath.Join(h.DataDir, "files", bob.ID, "endpoint.txt"), []byte("endpoint drift"), 0o640); err != nil {
		t.Fatalf("write endpoint drift file: %v", err)
	}

	resp := postJSON(t, h, "/api/admin/reconcile", `{}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous reconcile status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}

	resp = postJSON(t, h, "/api/admin/reconcile", `{}`, bobCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("user reconcile status = %d, want %d; body %s", resp.StatusCode, http.StatusForbidden, readBody(t, resp))
	}

	resp = postJSON(t, h, "/api/admin/reconcile", `{}`, adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin reconcile status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload reconcileResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode reconcile response: %v", err)
	}
	if payload.Reconcile.FilesAdded != 1 {
		t.Fatalf("FilesAdded = %d, want 1", payload.Reconcile.FilesAdded)
	}
	assertDBFile(t, h.DB, bob.ID, "endpoint.txt", int64(len("endpoint drift")), false)
}

func TestReconcileRunsOnStartupAndConfiguredInterval(t *testing.T) {
	dataDir := t.TempDir()
	publicBaseURL, err := url.Parse("http://example.test")
	if err != nil {
		t.Fatalf("parse public base url: %v", err)
	}
	cfg := config.Config{
		Port:              "0",
		DataDir:           dataDir,
		DBPath:            filepath.Join(dataDir, config.DBFileName),
		PublicBaseURL:     publicBaseURL,
		ReconcileInterval: 10 * time.Millisecond,
	}
	database, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	userID := "startup-user"
	rootFolderID := "startup-root"
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := database.Exec(`
INSERT INTO users (id, username, username_normalized, password_hash, role, created_at, updated_at)
VALUES (?, 'startup', 'startup', 'hash', 'admin', ?, ?)`,
		userID, now, now); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := database.Exec(`
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES (?, ?, NULL, '', ?, ?)`,
		rootFolderID, userID, now, now); err != nil {
		t.Fatalf("insert root folder: %v", err)
	}
	userRoot := filepath.Join(dataDir, "files", userID)
	if err := os.MkdirAll(userRoot, 0o750); err != nil {
		t.Fatalf("create user root: %v", err)
	}
	if err := os.WriteFile(filepath.Join(userRoot, "startup.txt"), []byte("startup drift"), 0o640); err != nil {
		t.Fatalf("write startup drift: %v", err)
	}

	app := server.New(cfg, database)
	defer app.Close()

	waitForDBFile(t, database, userID, "startup.txt")
	if err := os.WriteFile(filepath.Join(userRoot, "interval.txt"), []byte("interval drift"), 0o640); err != nil {
		t.Fatalf("write interval drift: %v", err)
	}
	waitForDBFile(t, database, userID, "interval.txt")
}

func uploadCompleteFile(t *testing.T, h *testutil.Harness, folderID, name string, body []byte, cookie *http.Cookie) string {
	t.Helper()
	location := createTusUpload(t, h, folderID, name, "text/plain", int64(len(body)), cookie)
	resp := patchTusUpload(t, location, 0, body, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("complete upload status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("completed upload missing Holdfast-File-ID")
	}
	return fileID
}

func assertDBFile(t *testing.T, database *sql.DB, userID, name string, size int64, deleted bool) {
	t.Helper()
	var gotSize int64
	var deletedAt sql.NullString
	if err := database.QueryRow(`
SELECT size_bytes, deleted_at
FROM files
WHERE user_id = ? AND name = ?
ORDER BY created_at DESC
LIMIT 1`,
		userID, name).Scan(&gotSize, &deletedAt); err != nil {
		t.Fatalf("query File %s: %v", name, err)
	}
	if gotSize != size {
		t.Fatalf("%s size = %d, want %d", name, gotSize, size)
	}
	if deletedAt.Valid != deleted {
		t.Fatalf("%s deleted = %t, want %t", name, deletedAt.Valid, deleted)
	}
}

func waitForDBFile(t *testing.T, database *sql.DB, userID, name string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		var count int
		if err := database.QueryRow("SELECT COUNT(*) FROM files WHERE user_id = ? AND name = ? AND deleted_at IS NULL", userID, name).Scan(&count); err != nil {
			t.Fatalf("query File %s: %v", name, err)
		}
		if count == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for reconciled File %s", name)
}

func sha256Hex(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
