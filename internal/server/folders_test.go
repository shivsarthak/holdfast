package server_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

type folderResponse struct {
	ID       string  `json:"id"`
	UserID   string  `json:"user_id"`
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
}

type folderContentsResponse struct {
	Folder  folderResponse   `json:"folder"`
	Folders []folderResponse `json:"folders"`
	Files   []any            `json:"files"`
}

func TestUserCanCreateAndListFoldersFromDatabaseSourceOfTruth(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	resp := postJSON(t, h, "/api/folders/"+alice.RootFolderID+"/folders", `{"name":"Projects"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create Projects status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var createPayload struct {
		Folder folderResponse `json:"folder"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createPayload); err != nil {
		t.Fatalf("decode create folder response: %v", err)
	}
	projects := createPayload.Folder
	if projects.ID == "" || projects.ID == projects.Name || projects.ID == "Projects" {
		t.Fatalf("created folder ID = %q, want stable ID independent of name", projects.ID)
	}
	if projects.UserID != alice.ID || projects.ParentID == nil || *projects.ParentID != alice.RootFolderID || projects.Name != "Projects" {
		t.Fatalf("created folder = %#v, want Alice Projects under root", projects)
	}

	var dbFolderCount int
	if err := h.DB.QueryRow(`
SELECT COUNT(*)
FROM folders
WHERE id = ? AND user_id = ? AND parent_id = ? AND name = ?`,
		projects.ID, alice.ID, alice.RootFolderID, "Projects",
	).Scan(&dbFolderCount); err != nil {
		t.Fatalf("query created folder: %v", err)
	}
	if dbFolderCount != 1 {
		t.Fatalf("created folder rows = %d, want 1", dbFolderCount)
	}

	projectsPath := filepath.Join(h.DataDir, "files", alice.ID, "Projects")
	assertDirectoryExists(t, projectsPath)

	resp = postJSON(t, h, "/api/folders/"+projects.ID+"/folders", `{"name":"Specs"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create nested Specs status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	assertDirectoryExists(t, filepath.Join(projectsPath, "Specs"))

	if err := os.Mkdir(filepath.Join(h.DataDir, "files", alice.ID, "Shadow"), 0o750); err != nil {
		t.Fatalf("create disk-only folder: %v", err)
	}
	if _, err := h.DB.Exec(`
INSERT INTO folders (id, user_id, parent_id, name)
VALUES ('db-only-folder-id', ?, ?, 'DB Only')`,
		alice.ID, alice.RootFolderID,
	); err != nil {
		t.Fatalf("insert DB-only folder: %v", err)
	}

	resp = getWithCookie(t, h, "/api/folders/"+alice.RootFolderID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list root status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var listPayload folderContentsResponse
	if err := json.NewDecoder(resp.Body).Decode(&listPayload); err != nil {
		t.Fatalf("decode folder listing: %v", err)
	}
	if listPayload.Folder.ID != alice.RootFolderID || listPayload.Folder.UserID != alice.ID {
		t.Fatalf("listed folder = %#v, want Alice root", listPayload.Folder)
	}
	if !hasFolder(listPayload.Folders, projects.ID, "Projects") {
		t.Fatalf("listing folders = %#v, want created Projects folder", listPayload.Folders)
	}
	if !hasFolder(listPayload.Folders, "db-only-folder-id", "DB Only") {
		t.Fatalf("listing folders = %#v, want DB-only folder", listPayload.Folders)
	}
	if hasFolder(listPayload.Folders, "", "Shadow") {
		t.Fatalf("listing folders = %#v, did not want disk-only folder", listPayload.Folders)
	}
	if len(listPayload.Files) != 0 {
		t.Fatalf("listing files = %#v, want empty files until Upload is implemented", listPayload.Files)
	}
}

func TestUserCannotListOrCreateWithinAnotherUsersFolder(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	resp := getWithCookie(t, h, "/api/folders/"+bob.RootFolderID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice list Bob root status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	resp = postJSON(t, h, "/api/folders/"+bob.RootFolderID+"/folders", `{"name":"Intrusion"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice create in Bob root status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	var intrusionRows int
	if err := h.DB.QueryRow("SELECT COUNT(*) FROM folders WHERE name = 'Intrusion'").Scan(&intrusionRows); err != nil {
		t.Fatalf("query intrusion folder rows: %v", err)
	}
	if intrusionRows != 0 {
		t.Fatalf("intrusion folder rows = %d, want 0", intrusionRows)
	}
	if _, err := os.Stat(filepath.Join(h.DataDir, "files", bob.ID, "Intrusion")); !os.IsNotExist(err) {
		t.Fatalf("Bob intrusion directory stat error = %v, want not exists", err)
	}

	resp = postJSON(t, h, "/api/folders/"+alice.RootFolderID+"/folders", `{"name":"Alice Only"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Alice create in own root status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
}

func assertDirectoryExists(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat directory %s: %v", path, err)
	}
	if !info.IsDir() {
		t.Fatalf("path %s is not a directory", path)
	}
}

func hasFolder(folders []folderResponse, id, name string) bool {
	for _, folder := range folders {
		if folder.Name != name {
			continue
		}
		if id == "" || folder.ID == id {
			return true
		}
	}
	return false
}
