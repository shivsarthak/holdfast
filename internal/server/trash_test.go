package server_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/shivsarthak/holdfast/internal/config"
	"github.com/shivsarthak/holdfast/internal/testutil"
)

type trashFileResponse struct {
	ID        string `json:"id"`
	FolderID  string `json:"folder_id"`
	Name      string `json:"name"`
	DeletedAt string `json:"deleted_at"`
}

type trashFolderResponse struct {
	ID        string  `json:"id"`
	ParentID  *string `json:"parent_id"`
	Name      string  `json:"name"`
	DeletedAt string  `json:"deleted_at"`
}

type trashListResponse struct {
	Files   []trashFileResponse   `json:"files"`
	Folders []trashFolderResponse `json:"folders"`
}

func TestTrashSoftDeletesFileAndRestoresWithAutoRename(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	body := []byte("trash file bytes")
	fileID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", body, aliceCookie)

	resp := deleteWithCookie(t, h, "/api/files/"+fileID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete file status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	var deletedAt string
	if err := h.DB.QueryRow("SELECT deleted_at FROM files WHERE id = ? AND user_id = ?", fileID, alice.ID).Scan(&deletedAt); err != nil {
		t.Fatalf("query soft-deleted file: %v", err)
	}
	if deletedAt == "" {
		t.Fatal("deleted_at is empty, want timestamp")
	}
	assertPathNotExists(t, filepath.Join(h.DataDir, "files", alice.ID, "report.txt"))
	assertFileBytes(t, filepath.Join(h.DataDir, "trash", alice.ID, fileID), body)

	if files := listFolderFiles(t, h, alice.RootFolderID, aliceCookie); len(files) != 0 {
		t.Fatalf("active files = %#v, want soft-deleted file hidden", files)
	}
	resp = getWithCookie(t, h, "/api/files/"+fileID+"/download", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("download trashed file status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	trash := listTrash(t, h, aliceCookie)
	if len(trash.Files) != 1 || trash.Files[0].ID != fileID || trash.Files[0].Name != "report.txt" || trash.Files[0].DeletedAt == "" {
		t.Fatalf("trash files = %#v, want report.txt", trash.Files)
	}
	if len(trash.Folders) != 0 {
		t.Fatalf("trash folders = %#v, want none", trash.Folders)
	}

	_ = uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", []byte("new active report"), aliceCookie)
	resp = requestWithCookie(t, h, http.MethodPost, "/api/trash/files/"+fileID+"/restore", "", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		File operationFileResponse `json:"file"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode restore file response: %v", err)
	}
	if payload.File.ID != fileID || payload.File.Name != "report (1).txt" || payload.File.FolderID != alice.RootFolderID {
		t.Fatalf("restored file = %#v, want same ID auto-renamed to report (1).txt", payload.File)
	}
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "report (1).txt"), body)
	assertPathNotExists(t, filepath.Join(h.DataDir, "trash", alice.ID, fileID))
	assertDownloadBytes(t, h, "/api/files/"+fileID+"/download", aliceCookie, body)
}

func TestTrashSoftDeletesFolderTreeAndRestoresWithAutoRename(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	childID := uploadTestFile(t, h, docs.ID, "inside.txt", "text/plain", []byte("inside folder"), aliceCookie)

	resp := deleteWithCookie(t, h, "/api/folders/"+docs.ID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete folder status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	var folderDeletedAt, fileDeletedAt string
	if err := h.DB.QueryRow("SELECT deleted_at FROM folders WHERE id = ? AND user_id = ?", docs.ID, alice.ID).Scan(&folderDeletedAt); err != nil {
		t.Fatalf("query deleted folder: %v", err)
	}
	if err := h.DB.QueryRow("SELECT deleted_at FROM files WHERE id = ? AND user_id = ?", childID, alice.ID).Scan(&fileDeletedAt); err != nil {
		t.Fatalf("query deleted child file: %v", err)
	}
	if folderDeletedAt == "" || fileDeletedAt == "" {
		t.Fatalf("deleted_at folder/file = %q/%q, want timestamps", folderDeletedAt, fileDeletedAt)
	}
	assertPathNotExists(t, filepath.Join(h.DataDir, "files", alice.ID, "Docs"))
	assertFileBytes(t, filepath.Join(h.DataDir, "trash", alice.ID, docs.ID, "inside.txt"), []byte("inside folder"))

	resp = getWithCookie(t, h, "/api/files/"+childID+"/download", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("download child of trashed folder status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
	trash := listTrash(t, h, aliceCookie)
	if len(trash.Folders) != 1 || trash.Folders[0].ID != docs.ID || trash.Folders[0].Name != "Docs" {
		t.Fatalf("trash folders = %#v, want Docs", trash.Folders)
	}
	if len(trash.Files) != 0 {
		t.Fatalf("trash files = %#v, want child file hidden under trashed folder", trash.Files)
	}

	_ = createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	resp = requestWithCookie(t, h, http.MethodPost, "/api/trash/folders/"+docs.ID+"/restore", "", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		Folder folderResponse `json:"folder"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode restore folder response: %v", err)
	}
	if payload.Folder.ID != docs.ID || payload.Folder.Name != "Docs (1)" || payload.Folder.ParentID == nil || *payload.Folder.ParentID != alice.RootFolderID {
		t.Fatalf("restored folder = %#v, want same ID auto-renamed to Docs (1)", payload.Folder)
	}
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "Docs (1)", "inside.txt"), []byte("inside folder"))
	assertPathNotExists(t, filepath.Join(h.DataDir, "trash", alice.ID, docs.ID))
	assertDownloadBytes(t, h, "/api/files/"+childID+"/download", aliceCookie, []byte("inside folder"))
}

func TestEmptyTrashPermanentlyRemovesRowsAndDisk(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	fileID := uploadTestFile(t, h, alice.RootFolderID, "old.txt", "text/plain", []byte("remove file"), aliceCookie)
	folder := createTestFolder(t, h, alice.RootFolderID, "Old Folder", aliceCookie)
	childID := uploadTestFile(t, h, folder.ID, "child.txt", "text/plain", []byte("remove child"), aliceCookie)

	for _, path := range []string{"/api/files/" + fileID, "/api/folders/" + folder.ID} {
		resp := deleteWithCookie(t, h, path, aliceCookie)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("delete %s status = %d, want %d; body %s", path, resp.StatusCode, http.StatusNoContent, readBody(t, resp))
		}
	}

	resp := deleteWithCookie(t, h, "/api/trash", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("empty trash status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	assertNoRows(t, h, "SELECT COUNT(*) FROM files WHERE id IN (?, ?)", fileID, childID)
	assertNoRows(t, h, "SELECT COUNT(*) FROM folders WHERE id = ?", folder.ID)
	assertPathNotExists(t, filepath.Join(h.DataDir, "trash", alice.ID, fileID))
	assertPathNotExists(t, filepath.Join(h.DataDir, "trash", alice.ID, folder.ID))
	trash := listTrash(t, h, aliceCookie)
	if len(trash.Files) != 0 || len(trash.Folders) != 0 {
		t.Fatalf("trash = %#v, want empty", trash)
	}
}

func TestTrashPurgeRemovesExpiredItemsInBackground(t *testing.T) {
	h := testutil.NewHarness(t, func(cfg *config.Config) {
		cfg.TrashRetention = time.Millisecond
		cfg.TrashPurgeInterval = 5 * time.Millisecond
	})
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	fileID := uploadTestFile(t, h, alice.RootFolderID, "expired.txt", "text/plain", []byte("purged"), aliceCookie)
	resp := deleteWithCookie(t, h, "/api/files/"+fileID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete file status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	waitFor(t, 2*time.Second, func() bool {
		trash := listTrash(t, h, aliceCookie)
		return len(trash.Files) == 0 && len(trash.Folders) == 0
	})
	assertNoRows(t, h, "SELECT COUNT(*) FROM files WHERE id = ?", fileID)
	assertPathNotExists(t, filepath.Join(h.DataDir, "trash", alice.ID, fileID))
}

func TestTrashIsIsolatedPerUser(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	aliceFileID := uploadTestFile(t, h, alice.RootFolderID, "alice.txt", "text/plain", []byte("alice trash"), aliceCookie)
	resp := deleteWithCookie(t, h, "/api/files/"+aliceFileID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("Alice delete status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	bobTrash := listTrash(t, h, bobCookie)
	if len(bobTrash.Files) != 0 || len(bobTrash.Folders) != 0 {
		t.Fatalf("Bob trash = %#v, want empty", bobTrash)
	}
	resp = requestWithCookie(t, h, http.MethodPost, "/api/trash/files/"+aliceFileID+"/restore", "", bobCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Bob restore Alice file status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
	resp = deleteWithCookie(t, h, "/api/trash", bobCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("Bob empty trash status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	aliceTrash := listTrash(t, h, aliceCookie)
	if len(aliceTrash.Files) != 1 || aliceTrash.Files[0].ID != aliceFileID {
		t.Fatalf("Alice trash = %#v, want Alice file still present", aliceTrash)
	}
	assertFileBytes(t, filepath.Join(h.DataDir, "trash", alice.ID, aliceFileID), []byte("alice trash"))
	if bob.ID == "" {
		t.Fatal("Bob ID is empty")
	}
}

func listTrash(t *testing.T, h *testutil.Harness, cookie *http.Cookie) trashListResponse {
	t.Helper()
	resp := getWithCookie(t, h, "/api/trash", cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list trash status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload trashListResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode trash response: %v", err)
	}
	return payload
}

func assertNoRows(t *testing.T, h *testutil.Harness, query string, args ...any) {
	t.Helper()
	var count int
	if err := h.DB.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("query row count: %v", err)
	}
	if count != 0 {
		t.Fatalf("%s with %v count = %d, want 0", query, args, count)
	}
}

func waitFor(t *testing.T, timeout time.Duration, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if done() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out waiting for condition")
}

func TestRootFolderCannotBeDeleted(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	resp := deleteWithCookie(t, h, "/api/folders/"+alice.RootFolderID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("delete root folder status = %d, want %d; body %s", resp.StatusCode, http.StatusBadRequest, readBody(t, resp))
	}
}
