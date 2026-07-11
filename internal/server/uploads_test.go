package server_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

type listedFileResponse struct {
	ID          string `json:"id"`
	FolderID    string `json:"folder_id"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
}

func TestTusUploadResumeAutoRenameAndDownload(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	body := []byte("first chunk then resumed chunk")
	uploadLocation := createTusUpload(t, h, alice.RootFolderID, "report.pdf", "application/pdf", int64(len(body)), aliceCookie)
	uploadID := uploadIDFromLocation(t, uploadLocation)

	firstChunk := body[:11]
	resp := patchTusUpload(t, uploadLocation, 0, firstChunk, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("first PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	if got := resp.Header.Get("Upload-Offset"); got != strconv.Itoa(len(firstChunk)) {
		t.Fatalf("first PATCH Upload-Offset = %q, want %d", got, len(firstChunk))
	}

	tempUploadPath := filepath.Join(h.DataDir, "uploads", alice.ID, uploadID)
	assertFileBytes(t, tempUploadPath, firstChunk)

	resp = headTusUpload(t, uploadLocation, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("HEAD status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	if got := resp.Header.Get("Upload-Offset"); got != strconv.Itoa(len(firstChunk)) {
		t.Fatalf("HEAD Upload-Offset = %q, want %d", got, len(firstChunk))
	}

	resp = patchTusUpload(t, uploadLocation, int64(len(firstChunk)), body[len(firstChunk):], aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("resume PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("completed upload missing Holdfast-File-ID")
	}

	var storedName string
	var storedSize int64
	if err := h.DB.QueryRow(`
SELECT name, size_bytes
FROM files
WHERE id = ? AND user_id = ? AND folder_id = ?`,
		fileID, alice.ID, alice.RootFolderID,
	).Scan(&storedName, &storedSize); err != nil {
		t.Fatalf("query completed File: %v", err)
	}
	if storedName != "report.pdf" || storedSize != int64(len(body)) {
		t.Fatalf("completed File name/size = %q/%d, want report.pdf/%d", storedName, storedSize, len(body))
	}
	firstPath := filepath.Join(h.DataDir, "files", alice.ID, "report.pdf")
	assertFileBytes(t, firstPath, body)
	assertDownloadBytes(t, h, "/api/files/"+fileID+"/download", aliceCookie, body)

	secondBody := []byte("second upload keeps first bytes intact")
	secondLocation := createTusUpload(t, h, alice.RootFolderID, "report.pdf", "application/pdf", int64(len(secondBody)), aliceCookie)
	resp = patchTusUpload(t, secondLocation, 0, secondBody, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("second PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	secondFileID := resp.Header.Get("Holdfast-File-ID")
	if secondFileID == "" || secondFileID == fileID {
		t.Fatalf("second Holdfast-File-ID = %q, want new non-empty ID", secondFileID)
	}

	files := listFolderFiles(t, h, alice.RootFolderID, aliceCookie)
	if !hasListedFile(files, fileID, "report.pdf", int64(len(body))) {
		t.Fatalf("files = %#v, want original report.pdf", files)
	}
	if !hasListedFile(files, secondFileID, "report (1).pdf", int64(len(secondBody))) {
		t.Fatalf("files = %#v, want auto-renamed report (1).pdf", files)
	}
	assertFileBytes(t, firstPath, body)
	assertFileBytes(t, filepath.Join(h.DataDir, "files", alice.ID, "report (1).pdf"), secondBody)
	assertDownloadBytes(t, h, "/api/files/"+secondFileID+"/download", aliceCookie, secondBody)
}

func TestDownloadDispositionHardening(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	cases := []struct {
		name            string
		fileName        string
		contentType     string
		wantInlineHonor bool
	}{
		{"html forced to attachment", "evil.html", "text/html", false},
		{"svg forced to attachment", "evil.svg", "image/svg+xml", false},
		{"png stays inline", "photo.png", "image/png", true},
		{"pdf stays inline", "report.pdf", "application/pdf", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte("<script>alert(1)</script>")
			location := createTusUpload(t, h, alice.RootFolderID, tc.fileName, tc.contentType, int64(len(body)), aliceCookie)
			resp := patchTusUpload(t, location, 0, body, aliceCookie)
			resp.Body.Close()
			fileID := resp.Header.Get("Holdfast-File-ID")
			if fileID == "" {
				t.Fatalf("upload did not complete")
			}

			resp = getWithCookie(t, h, "/api/files/"+fileID+"/download?disposition=inline", aliceCookie)
			defer resp.Body.Close()
			if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
				t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
			}
			disposition, _, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
			if err != nil {
				t.Fatalf("parse Content-Disposition %q: %v", resp.Header.Get("Content-Disposition"), err)
			}
			wantDisposition := "attachment"
			if tc.wantInlineHonor {
				wantDisposition = "inline"
			}
			if disposition != wantDisposition {
				t.Fatalf("Content-Disposition = %q, want %q for %s", disposition, wantDisposition, tc.contentType)
			}
		})
	}
}

func TestUserCannotUploadIntoOrDownloadFromAnotherUsersTree(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	bob := createUser(t, h, adminCookie, "bob", "bob password")
	aliceCookie := loginUser(t, h, "alice", "alice password")
	bobCookie := loginUser(t, h, "bob", "bob password")

	resp := createTusUploadResponse(t, h, bob.RootFolderID, "intrusion.txt", "text/plain", 5, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice create upload in Bob root status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}

	bobBody := []byte("bob bytes")
	bobLocation := createTusUpload(t, h, bob.RootFolderID, "private.txt", "text/plain", int64(len(bobBody)), bobCookie)
	bobUploadID := uploadIDFromLocation(t, bobLocation)

	resp = patchTusUpload(t, bobLocation, 0, []byte("bad"), aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice PATCH Bob upload status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
	assertFileBytes(t, filepath.Join(h.DataDir, "uploads", bob.ID, bobUploadID), nil)

	resp = patchTusUpload(t, bobLocation, 0, bobBody, bobCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("Bob PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	bobFileID := resp.Header.Get("Holdfast-File-ID")
	if bobFileID == "" {
		t.Fatalf("Bob completed upload missing Holdfast-File-ID")
	}

	resp = getWithCookie(t, h, "/api/files/"+bobFileID+"/download", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("Alice download Bob File status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
	assertDownloadBytes(t, h, "/api/files/"+bobFileID+"/download", bobCookie, bobBody)
	if files := listFolderFiles(t, h, alice.RootFolderID, aliceCookie); len(files) != 0 {
		t.Fatalf("Alice files = %#v, want none", files)
	}
}

func createTusUpload(t *testing.T, h *testutil.Harness, folderID, name, contentType string, length int64, cookie *http.Cookie) string {
	t.Helper()
	resp := createTusUploadResponse(t, h, folderID, name, contentType, length, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create upload status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	location := resp.Header.Get("Location")
	if location == "" {
		t.Fatalf("create upload missing Location")
	}
	if got := resp.Header.Get("Upload-Offset"); got != "0" {
		t.Fatalf("create upload Upload-Offset = %q, want 0", got)
	}
	return location
}

func createTusUploadResponse(t *testing.T, h *testutil.Harness, folderID, name, contentType string, length int64, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, h.URL("/api/folders/"+folderID+"/uploads"), nil)
	if err != nil {
		t.Fatalf("NewRequest create upload: %v", err)
	}
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Length", strconv.FormatInt(length, 10))
	req.Header.Set("Upload-Metadata", "filename "+base64.StdEncoding.EncodeToString([]byte(name))+",filetype "+base64.StdEncoding.EncodeToString([]byte(contentType)))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := h.Client().Do(req)
	if err != nil {
		t.Fatalf("POST create upload: %v", err)
	}
	return resp
}

func patchTusUpload(t *testing.T, location string, offset int64, body []byte, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPatch, location, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest PATCH upload: %v", err)
	}
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Offset", strconv.FormatInt(offset, 10))
	req.Header.Set("Content-Type", "application/offset+octet-stream")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PATCH upload: %v", err)
	}
	return resp
}

func headTusUpload(t *testing.T, location string, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodHead, location, nil)
	if err != nil {
		t.Fatalf("NewRequest HEAD upload: %v", err)
	}
	req.Header.Set("Tus-Resumable", "1.0.0")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("HEAD upload: %v", err)
	}
	return resp
}

func listFolderFiles(t *testing.T, h *testutil.Harness, folderID string, cookie *http.Cookie) []listedFileResponse {
	t.Helper()
	resp := getWithCookie(t, h, "/api/folders/"+folderID, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		Files []listedFileResponse `json:"files"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode folder files: %v", err)
	}
	return payload.Files
}

func assertDownloadBytes(t *testing.T, h *testutil.Harness, downloadPath string, cookie *http.Cookie, want []byte) {
	t.Helper()
	resp := getWithCookie(t, h, downloadPath, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read download: %v", err)
	}
	if !bytes.Equal(body, want) {
		t.Fatalf("download bytes = %q, want %q", body, want)
	}
}

func assertFileBytes(t *testing.T, filePath string, want []byte) {
	t.Helper()
	body, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read file %s: %v", filePath, err)
	}
	if !bytes.Equal(body, want) {
		t.Fatalf("file %s bytes = %q, want %q", filePath, body, want)
	}
}

func uploadIDFromLocation(t *testing.T, location string) string {
	t.Helper()
	parsed, err := url.Parse(location)
	if err != nil {
		t.Fatalf("parse upload Location %q: %v", location, err)
	}
	uploadID := path.Base(parsed.Path)
	if uploadID == "." || uploadID == "/" || uploadID == "" {
		t.Fatalf("upload Location %q missing ID", location)
	}
	return uploadID
}

func hasListedFile(files []listedFileResponse, id, name string, size int64) bool {
	for _, file := range files {
		if file.ID == id && file.Name == name && file.SizeBytes == size {
			return true
		}
	}
	return false
}
