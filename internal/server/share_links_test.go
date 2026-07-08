package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"testing"

	"github.com/shivsarthak/cloud/internal/testutil"
)

type shareLinkCreatePayload struct {
	ShareLink shareLinkPayload `json:"share_link"`
}

type shareLinkPayload struct {
	ID         string `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	URL        string `json:"url"`
	CreatedAt  string `json:"created_at"`
}

type sharedFilePayload struct {
	ShareLink struct {
		TargetType string `json:"target_type"`
		TargetID   string `json:"target_id"`
	} `json:"share_link"`
	File        listedFileResponse `json:"file"`
	DownloadURL string             `json:"download_url"`
}

type sharedFolderPayload struct {
	ShareLink struct {
		TargetType string `json:"target_type"`
		TargetID   string `json:"target_id"`
	} `json:"share_link"`
	Folder struct {
		ID       string  `json:"id"`
		ParentID *string `json:"parent_id"`
		Name     string  `json:"name"`
	} `json:"folder"`
	Folders []struct {
		ID       string  `json:"id"`
		ParentID *string `json:"parent_id"`
		Name     string  `json:"name"`
	} `json:"folders"`
	Files []listedFileResponse `json:"files"`
}

func TestFileShareLinkAnonymousAccessRenameMoveTrashRestoreAndRevoke(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	body := []byte("shared report bytes")
	fileID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", body, aliceCookie)

	share := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	if share.TargetType != "file" || share.TargetID != fileID || share.ID == "" || share.CreatedAt == "" {
		t.Fatalf("created file Share Link = %#v, want file target", share)
	}
	token := tokenFromShareURL(t, share.URL, "")
	if len(token) < 22 {
		t.Fatalf("Share Link token length = %d, want at least 22 base64url chars for 128 bits", len(token))
	}
	var storedHash string
	if err := h.DB.QueryRow("SELECT token_hash FROM share_links WHERE id = ?", share.ID).Scan(&storedHash); err != nil {
		t.Fatalf("query Share Link token hash: %v", err)
	}
	if storedHash == token || len(storedHash) != 64 {
		t.Fatalf("stored token hash = %q, want SHA-256 hex hash rather than plaintext token", storedHash)
	}

	resolved := resolveSharedFile(t, share.URL)
	if resolved.ShareLink.TargetType != "file" || resolved.ShareLink.TargetID != fileID {
		t.Fatalf("resolved Share Link = %#v, want file target", resolved.ShareLink)
	}
	if resolved.File.ID != fileID || resolved.File.Name != "report.txt" {
		t.Fatalf("resolved file = %#v, want report.txt", resolved.File)
	}
	assertAnonymousDownloadBytes(t, share.URL+"/download", body)

	resp := anonymousRequest(t, http.MethodPost, share.URL+"/download", "")
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusNoContent {
		t.Fatalf("anonymous POST through Share Link status = %d, want non-success", resp.StatusCode)
	}

	resp = patchJSON(t, h, "/api/files/"+fileID, `{"name":"renamed.txt"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, share.URL+"/download", body)
	resolved = resolveSharedFile(t, share.URL)
	if resolved.File.Name != "renamed.txt" {
		t.Fatalf("resolved renamed file = %#v, want renamed.txt", resolved.File)
	}

	archive := createTestFolder(t, h, alice.RootFolderID, "Archive", aliceCookie)
	resp = postJSON(t, h, "/api/folders/"+archive.ID+"/move", `{"file_ids":["`+fileID+`"]}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("move shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, share.URL+"/download", body)

	resp = deleteWithCookie(t, h, "/api/files/"+fileID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("trash shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	resp = anonymousRequest(t, http.MethodGet, share.URL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusGone || !strings.Contains(readBody(t, resp), "unavailable") {
		t.Fatalf("trashed Share Link status/body = %d, want %d unavailable", resp.StatusCode, http.StatusGone)
	}

	resp = requestWithCookie(t, h, http.MethodPost, "/api/trash/files/"+fileID+"/restore", "", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, share.URL+"/download", body)

	resp = deleteWithCookie(t, h, "/api/share-links/"+share.ID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	resp = anonymousRequest(t, http.MethodGet, share.URL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("revoked Share Link resolve status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
}

func TestFolderShareLinkAnonymousBrowseDownloadBaseURLAndTrashRestore(t *testing.T) {
	h := testutil.NewHarness(t, testutil.WithPublicBaseURL("https://cloud.example/app"))
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	child := createTestFolder(t, h, docs.ID, "Child", aliceCookie)
	docsFileID := uploadTestFileThroughPublicBase(t, h, docs.ID, "readme.txt", "text/plain", []byte("docs bytes"), aliceCookie, "/app")
	childFileID := uploadTestFileThroughPublicBase(t, h, child.ID, "child.txt", "text/plain", []byte("child bytes"), aliceCookie, "/app")
	outsideFileID := uploadTestFileThroughPublicBase(t, h, alice.RootFolderID, "outside.txt", "text/plain", []byte("outside bytes"), aliceCookie, "/app")

	share := createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)
	if !strings.HasPrefix(share.URL, "https://cloud.example/app/api/share-links/") {
		t.Fatalf("Share Link URL = %q, want configured public base URL", share.URL)
	}
	token := tokenFromShareURL(t, share.URL, "/app")
	actualShareURL := h.URL("/api/share-links/" + url.PathEscape(token))

	listed := resolveSharedFolder(t, actualShareURL)
	if listed.ShareLink.TargetType != "folder" || listed.ShareLink.TargetID != docs.ID {
		t.Fatalf("resolved folder Share Link = %#v, want Docs target", listed.ShareLink)
	}
	if listed.Folder.ID != docs.ID || listed.Folder.Name != "Docs" || listed.Folder.ParentID != nil {
		t.Fatalf("shared root folder = %#v, want Docs with no exposed parent", listed.Folder)
	}
	if !hasListedFile(listed.Files, docsFileID, "readme.txt", int64(len("docs bytes"))) {
		t.Fatalf("shared root files = %#v, want readme.txt", listed.Files)
	}
	if len(listed.Folders) != 1 || listed.Folders[0].ID != child.ID || listed.Folders[0].Name != "Child" {
		t.Fatalf("shared root folders = %#v, want Child", listed.Folders)
	}

	childList := resolveSharedFolder(t, actualShareURL+"/folders/"+child.ID)
	if !hasListedFile(childList.Files, childFileID, "child.txt", int64(len("child bytes"))) {
		t.Fatalf("shared child files = %#v, want child.txt", childList.Files)
	}
	assertAnonymousDownloadBytes(t, actualShareURL+"/files/"+childFileID+"/download", []byte("child bytes"))

	resp := anonymousRequest(t, http.MethodGet, actualShareURL+"/files/"+outsideFileID+"/download", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("outside file download status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
	resp = anonymousRequest(t, http.MethodPost, actualShareURL+"/folders/"+docs.ID, `{"name":"write"}`)
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusNoContent {
		t.Fatalf("anonymous folder write through Share Link status = %d, want non-success", resp.StatusCode)
	}

	resp = patchJSON(t, h, "/api/folders/"+docs.ID, `{"name":"Reference"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename shared folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	archive := createTestFolder(t, h, alice.RootFolderID, "Archive", aliceCookie)
	resp = postJSON(t, h, "/api/folders/"+archive.ID+"/move", `{"folder_ids":["`+docs.ID+`"]}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("move shared folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	listed = resolveSharedFolder(t, actualShareURL)
	if listed.Folder.ID != docs.ID || listed.Folder.Name != "Reference" {
		t.Fatalf("shared folder after rename/move = %#v, want same ID named Reference", listed.Folder)
	}
	assertAnonymousDownloadBytes(t, actualShareURL+"/files/"+docsFileID+"/download", []byte("docs bytes"))

	resp = deleteWithCookie(t, h, "/api/folders/"+docs.ID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("trash shared folder status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	resp = anonymousRequest(t, http.MethodGet, actualShareURL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusGone || !strings.Contains(readBody(t, resp), "unavailable") {
		t.Fatalf("trashed folder Share Link status/body = %d, want %d unavailable", resp.StatusCode, http.StatusGone)
	}

	resp = requestWithCookie(t, h, http.MethodPost, "/api/trash/folders/"+docs.ID+"/restore", "", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore shared folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	listed = resolveSharedFolder(t, actualShareURL)
	if listed.Folder.ID != docs.ID || listed.Folder.Name != "Reference" {
		t.Fatalf("restored shared folder = %#v, want Reference", listed.Folder)
	}
	assertAnonymousDownloadBytes(t, actualShareURL+"/files/"+childFileID+"/download", []byte("child bytes"))
}

func createShareLink(t *testing.T, h *testutil.Harness, path string, cookie *http.Cookie) shareLinkPayload {
	t.Helper()
	resp := postJSON(t, h, path, `{}`, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var payload shareLinkCreatePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode Share Link response: %v", err)
	}
	return payload.ShareLink
}

func resolveSharedFile(t *testing.T, linkURL string) sharedFilePayload {
	t.Helper()
	resp := anonymousRequest(t, http.MethodGet, linkURL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload sharedFilePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode shared file response: %v", err)
	}
	return payload
}

func resolveSharedFolder(t *testing.T, linkURL string) sharedFolderPayload {
	t.Helper()
	resp := anonymousRequest(t, http.MethodGet, linkURL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve shared folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload sharedFolderPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode shared folder response: %v", err)
	}
	return payload
}

func assertAnonymousDownloadBytes(t *testing.T, linkURL string, want []byte) {
	t.Helper()
	resp := anonymousRequest(t, http.MethodGet, linkURL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("anonymous download status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read anonymous download: %v", err)
	}
	if !bytes.Equal(body, want) {
		t.Fatalf("anonymous download bytes = %q, want %q", body, want)
	}
}

func anonymousRequest(t *testing.T, method, linkURL, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, linkURL, strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest anonymous %s %s: %v", method, linkURL, err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("anonymous %s %s: %v", method, linkURL, err)
	}
	return resp
}

func uploadTestFileThroughPublicBase(t *testing.T, h *testutil.Harness, folderID, name, contentType string, body []byte, cookie *http.Cookie, publicBasePath string) string {
	t.Helper()
	location := createTusUpload(t, h, folderID, name, contentType, int64(len(body)), cookie)
	localLocation := localServerURLForPublicLocation(t, h, location, publicBasePath)
	resp := patchTusUpload(t, localLocation, 0, body, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("upload %q status = %d, want %d; body %s", name, resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Cloud-File-ID")
	if fileID == "" {
		t.Fatalf("upload %q missing Cloud-File-ID", name)
	}
	return fileID
}

func localServerURLForPublicLocation(t *testing.T, h *testutil.Harness, rawURL, publicBasePath string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse public URL %q: %v", rawURL, err)
	}
	localPath := parsed.Path
	if publicBasePath != "" {
		localPath = strings.TrimPrefix(localPath, publicBasePath)
	}
	return h.URL(localPath)
}

func tokenFromShareURL(t *testing.T, rawURL, publicBasePath string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse Share Link URL %q: %v", rawURL, err)
	}
	linkPath := parsed.Path
	if publicBasePath != "" {
		linkPath = strings.TrimPrefix(linkPath, publicBasePath)
	}
	if !strings.HasPrefix(linkPath, "/api/share-links/") {
		t.Fatalf("Share Link path = %q, want /api/share-links/{token}", parsed.Path)
	}
	token := path.Base(linkPath)
	if token == "." || token == "/" || token == "" {
		t.Fatalf("Share Link URL %q missing token", rawURL)
	}
	return token
}
