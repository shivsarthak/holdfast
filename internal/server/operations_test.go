package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

type operationFileResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	FolderID    string `json:"folder_id"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
}

type operationItemsResponse struct {
	Files   []operationFileResponse `json:"files"`
	Folders []folderResponse        `json:"folders"`
}

func TestRenameFileAndFolderPreservesIDsAndMirrorsDisk(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	body := []byte("rename keeps the file id stable")
	fileID := uploadTestFile(t, h, docs.ID, "notes.txt", "text/plain", body, aliceCookie)

	resp := patchJSON(t, h, "/api/files/"+fileID, `{"name":"renamed.txt"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var filePayload struct {
		File operationFileResponse `json:"file"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&filePayload); err != nil {
		t.Fatalf("decode rename file response: %v", err)
	}
	if filePayload.File.ID != fileID || filePayload.File.FolderID != docs.ID || filePayload.File.Name != "renamed.txt" {
		t.Fatalf("renamed file = %#v, want same ID in Docs named renamed.txt", filePayload.File)
	}

	var fileName string
	if err := h.DB.QueryRow("SELECT name FROM files WHERE id = ? AND user_id = ?", fileID, alice.ID).Scan(&fileName); err != nil {
		t.Fatalf("query renamed file: %v", err)
	}
	if fileName != "renamed.txt" {
		t.Fatalf("DB file name = %q, want renamed.txt", fileName)
	}
	assertPathNotExists(t, filepath.Join(h.DataDir, "files", alice.ID, "Docs", "notes.txt"))
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "Docs", "renamed.txt"), body)

	resp = patchJSON(t, h, "/api/folders/"+docs.ID, `{"name":"Archive"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var folderPayload struct {
		Folder folderResponse `json:"folder"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&folderPayload); err != nil {
		t.Fatalf("decode rename folder response: %v", err)
	}
	if folderPayload.Folder.ID != docs.ID || folderPayload.Folder.ParentID == nil || *folderPayload.Folder.ParentID != alice.RootFolderID || folderPayload.Folder.Name != "Archive" {
		t.Fatalf("renamed folder = %#v, want same ID under root named Archive", folderPayload.Folder)
	}

	var folderName string
	if err := h.DB.QueryRow("SELECT name FROM folders WHERE id = ? AND user_id = ?", docs.ID, alice.ID).Scan(&folderName); err != nil {
		t.Fatalf("query renamed folder: %v", err)
	}
	if folderName != "Archive" {
		t.Fatalf("DB folder name = %q, want Archive", folderName)
	}
	assertPathNotExists(t, filepath.Join(h.DataDir, "files", alice.ID, "Docs"))
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "Archive", "renamed.txt"), body)
	assertDownloadBytes(t, h, "/api/files/"+fileID+"/download", aliceCookie, body)
}

func TestMoveMultipleItemsAutoRenamesAndPreservesIDs(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	target := createTestFolder(t, h, alice.RootFolderID, "Target", aliceCookie)
	_ = uploadTestFile(t, h, target.ID, "report.txt", "text/plain", []byte("existing target report"), aliceCookie)
	_ = createTestFolder(t, h, target.ID, "FolderA", aliceCookie)

	fileBody := []byte("source report bytes")
	fileID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", fileBody, aliceCookie)
	sourceFolder := createTestFolder(t, h, alice.RootFolderID, "FolderA", aliceCookie)
	childBody := []byte("child file follows moved folder")
	childFileID := uploadTestFile(t, h, sourceFolder.ID, "inside.txt", "text/plain", childBody, aliceCookie)

	resp := postJSON(t, h, "/api/folders/"+target.ID+"/move", fmt.Sprintf(`{"file_ids":["%s"],"folder_ids":["%s"]}`, fileID, sourceFolder.ID), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("move items status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload operationItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode move response: %v", err)
	}
	if len(payload.Files) != 1 || payload.Files[0].ID != fileID || payload.Files[0].Name != "report (1).txt" || payload.Files[0].FolderID != target.ID {
		t.Fatalf("moved files = %#v, want source file ID in target as report (1).txt", payload.Files)
	}
	if len(payload.Folders) != 1 || payload.Folders[0].ID != sourceFolder.ID || payload.Folders[0].Name != "FolderA (1)" || payload.Folders[0].ParentID == nil || *payload.Folders[0].ParentID != target.ID {
		t.Fatalf("moved folders = %#v, want source folder ID in target as FolderA (1)", payload.Folders)
	}

	var dbFileName, dbFileFolderID string
	if err := h.DB.QueryRow("SELECT name, folder_id FROM files WHERE id = ? AND user_id = ?", fileID, alice.ID).Scan(&dbFileName, &dbFileFolderID); err != nil {
		t.Fatalf("query moved file: %v", err)
	}
	if dbFileName != "report (1).txt" || dbFileFolderID != target.ID {
		t.Fatalf("DB moved file name/folder = %q/%q, want report (1).txt/%s", dbFileName, dbFileFolderID, target.ID)
	}
	var dbFolderName, dbParentID string
	if err := h.DB.QueryRow("SELECT name, parent_id FROM folders WHERE id = ? AND user_id = ?", sourceFolder.ID, alice.ID).Scan(&dbFolderName, &dbParentID); err != nil {
		t.Fatalf("query moved folder: %v", err)
	}
	if dbFolderName != "FolderA (1)" || dbParentID != target.ID {
		t.Fatalf("DB moved folder name/parent = %q/%q, want FolderA (1)/%s", dbFolderName, dbParentID, target.ID)
	}

	assertPathNotExists(t, filepath.Join(h.DataDir, "files", alice.ID, "report.txt"))
	assertPathNotExists(t, filepath.Join(h.DataDir, "files", alice.ID, "FolderA"))
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "Target", "report (1).txt"), fileBody)
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "Target", "FolderA (1)", "inside.txt"), childBody)
	assertDownloadBytes(t, h, "/api/files/"+fileID+"/download", aliceCookie, fileBody)
	assertDownloadBytes(t, h, "/api/files/"+childFileID+"/download", aliceCookie, childBody)
}

func TestCopyFileCreatesNewIDDuplicatedBlobAndAutoRenames(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	target := createTestFolder(t, h, alice.RootFolderID, "Target", aliceCookie)
	_ = uploadTestFile(t, h, target.ID, "report.txt", "text/plain", []byte("existing target report"), aliceCookie)
	sourceBody := []byte("source bytes are duplicated")
	sourceID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", sourceBody, aliceCookie)

	resp := postJSON(t, h, "/api/folders/"+target.ID+"/copy", fmt.Sprintf(`{"file_ids":["%s"]}`, sourceID), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("copy file status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var payload operationItemsResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode copy response: %v", err)
	}
	if len(payload.Files) != 1 {
		t.Fatalf("copied files = %#v, want one file", payload.Files)
	}
	copied := payload.Files[0]
	if copied.ID == "" || copied.ID == sourceID || copied.FolderID != target.ID || copied.Name != "report (1).txt" {
		t.Fatalf("copied file = %#v, want new ID in target as report (1).txt", copied)
	}

	var copiedRows int
	if err := h.DB.QueryRow(`
SELECT COUNT(*)
FROM files
WHERE id = ? AND user_id = ? AND folder_id = ? AND name = ?`,
		copied.ID, alice.ID, target.ID, "report (1).txt").Scan(&copiedRows); err != nil {
		t.Fatalf("query copied file: %v", err)
	}
	if copiedRows != 1 {
		t.Fatalf("copied file rows = %d, want 1", copiedRows)
	}

	sourcePath := filepath.Join(h.DataDir, "files", alice.ID, "report.txt")
	copiedPath := filepath.Join(h.DataDir, "files", alice.ID, "Target", "report (1).txt")
	assertFileBytes(t, sourcePath, sourceBody)
	assertFileBytes(t, copiedPath, sourceBody)
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		t.Fatalf("stat source copy file: %v", err)
	}
	copiedInfo, err := os.Stat(copiedPath)
	if err != nil {
		t.Fatalf("stat copied file: %v", err)
	}
	if os.SameFile(sourceInfo, copiedInfo) {
		t.Fatalf("copied file shares the same filesystem file as source, want duplicated blob")
	}
	assertDownloadBytes(t, h, "/api/files/"+copied.ID+"/download", aliceCookie, sourceBody)

	sourceFolder := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	sourceChildID := uploadTestFile(t, h, sourceFolder.ID, "guide.txt", "text/plain", []byte("copied child bytes"), aliceCookie)
	_ = createTestFolder(t, h, target.ID, "Docs", aliceCookie)

	resp = postJSON(t, h, "/api/folders/"+target.ID+"/copy", fmt.Sprintf(`{"folder_ids":["%s"]}`, sourceFolder.ID), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("copy folder status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	payload = operationItemsResponse{}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode folder copy response: %v", err)
	}
	if len(payload.Folders) != 1 || payload.Folders[0].ID == sourceFolder.ID || payload.Folders[0].Name != "Docs (1)" || payload.Folders[0].ParentID == nil || *payload.Folders[0].ParentID != target.ID {
		t.Fatalf("copied folders = %#v, want new folder ID in target as Docs (1)", payload.Folders)
	}
	var copiedChildID string
	if err := h.DB.QueryRow(`
SELECT id
FROM files
WHERE user_id = ? AND folder_id = ? AND name = ?`,
		alice.ID, payload.Folders[0].ID, "guide.txt").Scan(&copiedChildID); err != nil {
		t.Fatalf("query copied child file: %v", err)
	}
	if copiedChildID == "" || copiedChildID == sourceChildID {
		t.Fatalf("copied child ID = %q, want new non-empty ID distinct from %q", copiedChildID, sourceChildID)
	}
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "Target", "Docs (1)", "guide.txt"), []byte("copied child bytes"))
}

func TestOperationsRejectCrossUserItemsAndTargets(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	aliceFileID := uploadTestFile(t, h, alice.RootFolderID, "mine.txt", "text/plain", []byte("alice bytes"), aliceCookie)
	bobFileID := uploadTestFile(t, h, bob.RootFolderID, "private.txt", "text/plain", []byte("bob bytes"), bobCookie)

	resp := patchJSON(t, h, "/api/files/"+bobFileID, `{"name":"stolen.txt"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice rename Bob file status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	resp = postJSON(t, h, "/api/folders/"+alice.RootFolderID+"/move", fmt.Sprintf(`{"file_ids":["%s"]}`, bobFileID), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice move Bob file status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	resp = postJSON(t, h, "/api/folders/"+alice.RootFolderID+"/copy", fmt.Sprintf(`{"file_ids":["%s"]}`, bobFileID), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice copy Bob file status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	resp = postJSON(t, h, "/api/folders/"+bob.RootFolderID+"/move", fmt.Sprintf(`{"file_ids":["%s"]}`, aliceFileID), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice move into Bob root status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "mine.txt"), []byte("alice bytes"))
	assertFileBytes(t, filepath.Join(h.DataDir, "files", bob.ID, "private.txt"), []byte("bob bytes"))
}

func setupAlice(t *testing.T) (*testutil.Harness, managedUserResponse, *http.Cookie) {
	t.Helper()
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")
	return h, alice, aliceCookie
}

func createTestFolder(t *testing.T, h *testutil.Harness, parentID, name string, cookie *http.Cookie) folderResponse {
	t.Helper()
	resp := postJSON(t, h, "/api/folders/"+parentID+"/folders", fmt.Sprintf(`{"name":%q}`, name), cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create folder %q status = %d, want %d; body %s", name, resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var payload struct {
		Folder folderResponse `json:"folder"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode create folder response: %v", err)
	}
	return payload.Folder
}

func uploadTestFile(t *testing.T, h *testutil.Harness, folderID, name, contentType string, body []byte, cookie *http.Cookie) string {
	t.Helper()
	location := createTusUpload(t, h, folderID, name, contentType, int64(len(body)), cookie)
	resp := patchTusUpload(t, location, 0, body, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("upload %q status = %d, want %d; body %s", name, resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("upload %q missing Holdfast-File-ID", name)
	}
	return fileID
}

func patchJSON(t *testing.T, h *testutil.Harness, path string, body string, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPatch, h.URL(path), strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := h.Client().Do(req)
	if err != nil {
		t.Fatalf("PATCH %s: %v", path, err)
	}
	return resp
}

func assertPathNotExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("path %s stat error = %v, want not exists", path, err)
	}
}
