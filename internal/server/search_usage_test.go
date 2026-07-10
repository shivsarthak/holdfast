package server_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

type searchListResponse struct {
	Query   string               `json:"query"`
	Folders []folderResponse     `json:"folders"`
	Files   []listedFileResponse `json:"files"`
}

type storageUsageResponse struct {
	UsedBytes int64 `json:"used_bytes"`
}

func TestFilenameSearchReturnsOnlyRequestingUsersActiveItems(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	projects := createTestFolder(t, h, alice.RootFolderID, "Project Plans", aliceCookie)
	archive := createTestFolder(t, h, alice.RootFolderID, "Archive", aliceCookie)
	reportID := uploadTestFile(t, h, projects.ID, "Q1 Project Report.txt", "text/plain", []byte("alice report"), aliceCookie)
	notesID := uploadTestFile(t, h, archive.ID, "planning-notes.md", "text/markdown", []byte("alice notes"), aliceCookie)
	trashedID := uploadTestFile(t, h, alice.RootFolderID, "project-trash.txt", "text/plain", []byte("trash"), aliceCookie)
	_ = createTestFolder(t, h, bob.RootFolderID, "Project Secrets", bobCookie)
	_ = uploadTestFile(t, h, bob.RootFolderID, "project-private.txt", "text/plain", []byte("bob private"), bobCookie)

	resp := deleteWithCookie(t, h, "/api/files/"+trashedID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete trashed fixture status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}

	substringResults := searchItems(t, h, "ject", aliceCookie)
	if substringResults.Query != "ject" {
		t.Fatalf("search query = %q, want ject", substringResults.Query)
	}
	if !hasFolder(substringResults.Folders, projects.ID, "Project Plans") {
		t.Fatalf("substring folders = %#v, want Alice Project Plans", substringResults.Folders)
	}
	if !hasSearchFile(substringResults.Files, reportID, "Q1 Project Report.txt") {
		t.Fatalf("substring files = %#v, want Alice Project Report", substringResults.Files)
	}
	if hasSearchFile(substringResults.Files, trashedID, "project-trash.txt") {
		t.Fatalf("substring files = %#v, did not want trashed file", substringResults.Files)
	}
	if hasFolder(substringResults.Folders, "", "Project Secrets") || hasSearchFile(substringResults.Files, "", "project-private.txt") {
		t.Fatalf("substring results = %#v/%#v, did not want Bob items", substringResults.Folders, substringResults.Files)
	}

	prefixResults := searchItems(t, h, "plan", aliceCookie)
	if !hasSearchFile(prefixResults.Files, notesID, "planning-notes.md") {
		t.Fatalf("prefix files = %#v, want planning-notes.md", prefixResults.Files)
	}
	if hasFolder(prefixResults.Folders, "", "Project Secrets") || hasSearchFile(prefixResults.Files, "", "project-private.txt") {
		t.Fatalf("prefix results = %#v/%#v, did not want Bob items", prefixResults.Folders, prefixResults.Files)
	}
}

func TestStorageUsageCountsTrashedFilesUntilPurgedAndDoesNotEnforceQuota(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	firstID := uploadTestFile(t, h, alice.RootFolderID, "first.bin", "application/octet-stream", []byte("12345"), aliceCookie)
	_ = uploadTestFile(t, h, alice.RootFolderID, "second.bin", "application/octet-stream", []byte("1234567"), aliceCookie)
	_ = uploadTestFile(t, h, bob.RootFolderID, "bob.bin", "application/octet-stream", []byte("bob-bytes"), bobCookie)

	usage := readStorageUsage(t, h, aliceCookie)
	if usage.UsedBytes != 12 {
		t.Fatalf("used bytes after uploads = %d, want 12", usage.UsedBytes)
	}
	bobUsage := readStorageUsage(t, h, bobCookie)
	if bobUsage.UsedBytes != 9 {
		t.Fatalf("Bob used bytes = %d, want 9", bobUsage.UsedBytes)
	}

	resp := deleteWithCookie(t, h, "/api/files/"+firstID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete first file status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	usage = readStorageUsage(t, h, aliceCookie)
	if usage.UsedBytes != 12 {
		t.Fatalf("used bytes after trash = %d, want trashed bytes still counted as 12", usage.UsedBytes)
	}

	resp = deleteWithCookie(t, h, "/api/trash", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("empty trash status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	usage = readStorageUsage(t, h, aliceCookie)
	if usage.UsedBytes != 7 {
		t.Fatalf("used bytes after purge = %d, want only unpurged bytes 7", usage.UsedBytes)
	}

	largeBody := []byte("display-only usage has no quota enforcement")
	largeID := uploadTestFile(t, h, alice.RootFolderID, "large.bin", "application/octet-stream", largeBody, aliceCookie)
	if largeID == "" {
		t.Fatal("large upload file ID is empty")
	}
	usage = readStorageUsage(t, h, aliceCookie)
	if usage.UsedBytes != 7+int64(len(largeBody)) {
		t.Fatalf("used bytes after large upload = %d, want %d", usage.UsedBytes, 7+len(largeBody))
	}
}

func searchItems(t *testing.T, h *testutil.Harness, query string, cookie *http.Cookie) searchListResponse {
	t.Helper()
	resp := getWithCookie(t, h, "/api/search?q="+url.QueryEscape(query), cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("search status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload searchListResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode search response: %v", err)
	}
	return payload
}

func readStorageUsage(t *testing.T, h *testutil.Harness, cookie *http.Cookie) storageUsageResponse {
	t.Helper()
	resp := getWithCookie(t, h, "/api/storage-usage", cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("storage usage status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload storageUsageResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode storage usage response: %v", err)
	}
	return payload
}

func hasSearchFile(files []listedFileResponse, id, name string) bool {
	for _, file := range files {
		if file.Name != name {
			continue
		}
		if id == "" || file.ID == id {
			return true
		}
	}
	return false
}
