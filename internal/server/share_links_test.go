package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shivsarthak/holdfast/internal/server"
	"github.com/shivsarthak/holdfast/internal/testutil"
)

type shareLinkCreatePayload struct {
	ShareLink shareLinkPayload `json:"share_link"`
}

type shareLinkPayload struct {
	ID                string `json:"id"`
	TargetType        string `json:"target_type"`
	TargetID          string `json:"target_id"`
	URL               string `json:"url"`
	Label             string `json:"label"`
	CreatedAt         string `json:"created_at"`
	PasswordProtected bool   `json:"password_protected"`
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
	apiShareURL := h.URL("/api/share-links/" + url.PathEscape(token))
	var storedHash string
	if err := h.DB.QueryRow("SELECT token_hash FROM share_links WHERE id = ?", share.ID).Scan(&storedHash); err != nil {
		t.Fatalf("query Share Link token hash: %v", err)
	}
	if storedHash == token || len(storedHash) != 64 {
		t.Fatalf("stored token hash = %q, want SHA-256 hex hash rather than plaintext token", storedHash)
	}

	resolved := resolveSharedFile(t, apiShareURL)
	if resolved.ShareLink.TargetType != "file" || resolved.ShareLink.TargetID != fileID {
		t.Fatalf("resolved Share Link = %#v, want file target", resolved.ShareLink)
	}
	if resolved.File.ID != fileID || resolved.File.Name != "report.txt" {
		t.Fatalf("resolved file = %#v, want report.txt", resolved.File)
	}
	assertAnonymousDownloadBytes(t, apiShareURL+"/download", body)

	resp := anonymousRequest(t, http.MethodPost, apiShareURL+"/download", "")
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusNoContent {
		t.Fatalf("anonymous POST through Share Link status = %d, want non-success", resp.StatusCode)
	}

	resp = patchJSON(t, h, "/api/files/"+fileID, `{"name":"renamed.txt"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, apiShareURL+"/download", body)
	resolved = resolveSharedFile(t, apiShareURL)
	if resolved.File.Name != "renamed.txt" {
		t.Fatalf("resolved renamed file = %#v, want renamed.txt", resolved.File)
	}

	archive := createTestFolder(t, h, alice.RootFolderID, "Archive", aliceCookie)
	resp = postJSON(t, h, "/api/folders/"+archive.ID+"/move", `{"file_ids":["`+fileID+`"]}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("move shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, apiShareURL+"/download", body)

	resp = deleteWithCookie(t, h, "/api/files/"+fileID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("trash shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	resp = anonymousRequest(t, http.MethodGet, apiShareURL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusGone || !strings.Contains(readBody(t, resp), "unavailable") {
		t.Fatalf("trashed Share Link status/body = %d, want %d unavailable", resp.StatusCode, http.StatusGone)
	}

	resp = requestWithCookie(t, h, http.MethodPost, "/api/trash/files/"+fileID+"/restore", "", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore shared file status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, apiShareURL+"/download", body)

	resp = deleteWithCookie(t, h, "/api/share-links/"+share.ID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	resp = anonymousRequest(t, http.MethodGet, apiShareURL, "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("revoked Share Link resolve status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
}

func TestFolderShareLinkAnonymousBrowseDownloadBaseURLAndTrashRestore(t *testing.T) {
	h := testutil.NewHarness(t, testutil.WithPublicBaseURL("https://holdfast.example/app"))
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
	if !strings.HasPrefix(share.URL, "https://holdfast.example/app/share/") {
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

func TestListShareLinksForFileAndFolder(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	fileID := uploadTestFile(t, h, alice.RootFolderID, "notes.txt", "text/plain", []byte("notes bytes"), aliceCookie)
	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)

	if links := listShareLinks(t, h, "/api/files/"+fileID+"/share-links", aliceCookie); len(links) != 0 {
		t.Fatalf("initial file Share Links = %#v, want none", links)
	}

	first := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	second := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	folderShare := createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)

	links := listShareLinks(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	if len(links) != 2 {
		t.Fatalf("file Share Links = %#v, want 2", links)
	}
	byID := map[string]shareLinkPayload{}
	for _, link := range links {
		byID[link.ID] = link
	}
	for _, created := range []shareLinkPayload{first, second} {
		listed, ok := byID[created.ID]
		if !ok {
			t.Fatalf("file Share Links %#v missing created link %q", links, created.ID)
		}
		if listed.URL != created.URL || listed.TargetType != "file" || listed.TargetID != fileID {
			t.Fatalf("listed Share Link = %#v, want %#v", listed, created)
		}
	}

	folderLinks := listShareLinks(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)
	if len(folderLinks) != 1 || folderLinks[0].ID != folderShare.ID || folderLinks[0].URL != folderShare.URL {
		t.Fatalf("folder Share Links = %#v, want the created folder link", folderLinks)
	}

	resp := deleteWithCookie(t, h, "/api/share-links/"+first.ID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	links = listShareLinks(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	if len(links) != 1 || links[0].ID != second.ID {
		t.Fatalf("file Share Links after revoke = %#v, want only %q", links, second.ID)
	}

	resp = requestWithCookie(t, h, http.MethodGet, "/api/files/does-not-exist/share-links", "", aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("list Share Links for unknown file status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}

	resp = requestWithCookie(t, h, http.MethodGet, "/api/files/"+fileID+"/share-links", "", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous list Share Links status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

type ownedShareLinkPayload struct {
	ID                string `json:"id"`
	TargetType        string `json:"target_type"`
	TargetID          string `json:"target_id"`
	URL               string `json:"url"`
	Label             string `json:"label"`
	CreatedAt         string `json:"created_at"`
	PasswordProtected bool   `json:"password_protected"`
	TargetName        string `json:"target_name"`
	TargetAvailable   bool   `json:"target_available"`
}

func TestFolderListingFlagsSharedChildren(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	plainFolder := createTestFolder(t, h, alice.RootFolderID, "Private", aliceCookie)
	fileID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", []byte("report bytes"), aliceCookie)
	plainFileID := uploadTestFile(t, h, alice.RootFolderID, "notes.txt", "text/plain", []byte("notes bytes"), aliceCookie)

	fileShare := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)

	listing := getFolderListing(t, h, alice.RootFolderID, aliceCookie)
	if len(listing.SharedFolderIDs) != 1 || listing.SharedFolderIDs[0] != docs.ID {
		t.Fatalf("shared_folder_ids = %#v, want [%q]", listing.SharedFolderIDs, docs.ID)
	}
	if len(listing.SharedFileIDs) != 1 || listing.SharedFileIDs[0] != fileID {
		t.Fatalf("shared_file_ids = %#v, want [%q]", listing.SharedFileIDs, fileID)
	}
	_ = plainFolder
	_ = plainFileID

	// Revoking the file's only link clears its flag; the folder keeps its own.
	resp := deleteWithCookie(t, h, "/api/share-links/"+fileShare.ID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke Share Link status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
	listing = getFolderListing(t, h, alice.RootFolderID, aliceCookie)
	if len(listing.SharedFileIDs) != 0 {
		t.Fatalf("shared_file_ids after revoke = %#v, want none", listing.SharedFileIDs)
	}
	if len(listing.SharedFolderIDs) != 1 {
		t.Fatalf("shared_folder_ids after revoke = %#v, want the folder link intact", listing.SharedFolderIDs)
	}
}

func getFolderListing(t *testing.T, h *testutil.Harness, folderID string, cookie *http.Cookie) struct {
	SharedFolderIDs []string `json:"shared_folder_ids"`
	SharedFileIDs   []string `json:"shared_file_ids"`
} {
	t.Helper()
	resp := requestWithCookie(t, h, http.MethodGet, "/api/folders/"+folderID, "", cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		SharedFolderIDs []string `json:"shared_folder_ids"`
		SharedFileIDs   []string `json:"shared_file_ids"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode folder listing: %v", err)
	}
	return payload
}

func TestShareLinkLabels(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	fileID := uploadTestFile(t, h, alice.RootFolderID, "brief.txt", "text/plain", []byte("brief bytes"), aliceCookie)

	// A labeled link echoes its (trimmed) label back on create and in listings.
	resp := postJSON(t, h, "/api/files/"+fileID+"/share-links", `{"label":"  For the design team  "}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create labeled Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var created shareLinkCreatePayload
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode labeled Share Link: %v", err)
	}
	if created.ShareLink.Label != "For the design team" {
		t.Fatalf("created label = %q, want trimmed label", created.ShareLink.Label)
	}

	// An unlabeled link (empty body object) stays unlabeled.
	plain := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	if plain.Label != "" {
		t.Fatalf("unlabeled Share Link label = %q, want empty", plain.Label)
	}

	links := listShareLinks(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	labels := map[string]string{}
	for _, link := range links {
		labels[link.ID] = link.Label
	}
	if labels[created.ShareLink.ID] != "For the design team" || labels[plain.ID] != "" {
		t.Fatalf("listed labels = %#v, want labeled and unlabeled links", labels)
	}

	owned := listAllShareLinks(t, h, aliceCookie)
	ownedLabels := map[string]string{}
	for _, link := range owned {
		ownedLabels[link.ID] = link.Label
	}
	if ownedLabels[created.ShareLink.ID] != "For the design team" {
		t.Fatalf("owned listing labels = %#v, want the created label", ownedLabels)
	}

	// Labels are a short note, not prose — over 120 characters is rejected.
	long := strings.Repeat("x", 121)
	resp = postJSON(t, h, "/api/files/"+fileID+"/share-links", `{"label":"`+long+`"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("overlong label status = %d, want %d; body %s", resp.StatusCode, http.StatusBadRequest, readBody(t, resp))
	}
}

func TestListAllShareLinksJoinsTargetsAndTracksAvailability(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	fileID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", []byte("report bytes"), aliceCookie)
	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)

	fileShare := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	folderShare := createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)
	revoked := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	resp := deleteWithCookie(t, h, "/api/share-links/"+revoked.ID, aliceCookie)
	resp.Body.Close()

	links := listAllShareLinks(t, h, aliceCookie)
	if len(links) != 2 {
		t.Fatalf("owned Share Links = %#v, want 2 (revoked excluded)", links)
	}
	byID := map[string]ownedShareLinkPayload{}
	for _, link := range links {
		byID[link.ID] = link
	}
	fileListed, ok := byID[fileShare.ID]
	if !ok || fileListed.TargetName != "report.txt" || !fileListed.TargetAvailable ||
		fileListed.URL != fileShare.URL || fileListed.TargetType != "file" {
		t.Fatalf("owned file Share Link = %#v, want available report.txt with URL %q", fileListed, fileShare.URL)
	}
	folderListed, ok := byID[folderShare.ID]
	if !ok || folderListed.TargetName != "Docs" || !folderListed.TargetAvailable {
		t.Fatalf("owned folder Share Link = %#v, want available Docs", folderListed)
	}

	// Trashing the file keeps its link listed but flips availability.
	resp = deleteWithCookie(t, h, "/api/files/"+fileID, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("trash shared file status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
	links = listAllShareLinks(t, h, aliceCookie)
	byID = map[string]ownedShareLinkPayload{}
	for _, link := range links {
		byID[link.ID] = link
	}
	if listed := byID[fileShare.ID]; listed.TargetAvailable || listed.TargetName != "report.txt" {
		t.Fatalf("trashed-target Share Link = %#v, want unavailable report.txt", listed)
	}
	if listed := byID[folderShare.ID]; !listed.TargetAvailable {
		t.Fatalf("folder Share Link = %#v, want still available", listed)
	}

	resp = requestWithCookie(t, h, http.MethodGet, "/api/share-links", "", nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous owned Share Links status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func listAllShareLinks(t *testing.T, h *testutil.Harness, cookie *http.Cookie) []ownedShareLinkPayload {
	t.Helper()
	resp := requestWithCookie(t, h, http.MethodGet, "/api/share-links", "", cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list owned Share Links status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		ShareLinks []ownedShareLinkPayload `json:"share_links"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode owned Share Links response: %v", err)
	}
	return payload.ShareLinks
}

func listShareLinks(t *testing.T, h *testutil.Harness, path string, cookie *http.Cookie) []shareLinkPayload {
	t.Helper()
	resp := requestWithCookie(t, h, http.MethodGet, path, "", cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list Share Links status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload struct {
		ShareLinks []shareLinkPayload `json:"share_links"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode Share Links response: %v", err)
	}
	return payload.ShareLinks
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
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("upload %q missing Holdfast-File-ID", name)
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
	if !strings.HasPrefix(linkPath, "/share/") {
		t.Fatalf("Share Link path = %q, want /share/{token}", parsed.Path)
	}
	token := path.Base(linkPath)
	if token == "." || token == "/" || token == "" {
		t.Fatalf("Share Link URL %q missing token", rawURL)
	}
	return token
}

// Shared previews are token-authorized exactly like shared downloads: in-scope
// files serve the cached thumbnail anonymously, out-of-scope files 404, a
// trashed target answers 410, a revoked link 404 — and anonymous requests
// never trigger preview generation.
func TestSharedFilePreviewAnonymousAccessScopeTrashAndRevoke(t *testing.T) {
	previewer := newFakePreviewer()
	h, alice, aliceCookie := setupAlice(t)
	h.App.SetPreviewer(previewer)

	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	insideID := uploadTestFile(t, h, docs.ID, "inside.png", "image/png", []byte("inside bytes"), aliceCookie)
	outsideID := uploadTestFile(t, h, alice.RootFolderID, "outside.png", "image/png", []byte("outside bytes"), aliceCookie)
	waitForPreviewGenerate(t, previewer)
	waitForPreviewGenerate(t, previewer)
	uploadGenerates := previewer.generateCallCount()

	previewPath := filepath.Join(h.DataDir, "shared-preview.png")
	previewBytes := []byte("shared preview bytes")
	if err := os.WriteFile(previewPath, previewBytes, 0o640); err != nil {
		t.Fatalf("write preview fixture: %v", err)
	}
	previewer.mu.Lock()
	previewer.previewAsset = server.PreviewAsset{Path: previewPath, ContentType: "image/png", Name: "preview.png"}
	previewer.mu.Unlock()

	share := createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)
	token := tokenFromShareURL(t, share.URL, "")
	shareURL := h.URL("/api/share-links/" + url.PathEscape(token))

	resp := anonymousRequest(t, http.MethodGet, shareURL+"/files/"+insideID+"/preview", "")
	got, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read shared preview: %v", err)
	}
	if resp.StatusCode != http.StatusOK || !bytes.Equal(got, previewBytes) {
		t.Fatalf("shared preview status/body = %d %q, want %d with fixture bytes", resp.StatusCode, got, http.StatusOK)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("shared preview missing nosniff header")
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "sandbox") {
		t.Fatalf("shared preview CSP = %q, want default-src 'none' with sandbox", csp)
	}

	resp = anonymousRequest(t, http.MethodGet, shareURL+"/files/"+outsideID+"/preview", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("out-of-scope shared preview status = %d, want %d; body %s", resp.StatusCode, http.StatusNotFound, readBody(t, resp))
	}
	if got := previewer.generateCallCount(); got != uploadGenerates {
		t.Fatalf("Generate calls after anonymous previews = %d, want %d (uploads only)", got, uploadGenerates)
	}

	fileShare := createShareLink(t, h, "/api/files/"+insideID+"/share-links", aliceCookie)
	fileToken := tokenFromShareURL(t, fileShare.URL, "")
	fileShareURL := h.URL("/api/share-links/" + url.PathEscape(fileToken))

	resp = anonymousRequest(t, http.MethodGet, fileShareURL+"/files/"+insideID+"/preview", "")
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("file-link shared preview status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	resp = anonymousRequest(t, http.MethodGet, fileShareURL+"/files/"+outsideID+"/preview", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("file-link preview of other file status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}

	deleteResp := deleteWithCookie(t, h, "/api/files/"+insideID, aliceCookie)
	deleteResp.Body.Close()
	if deleteResp.StatusCode != http.StatusNoContent {
		t.Fatalf("trash shared file status = %d, want %d", deleteResp.StatusCode, http.StatusNoContent)
	}
	resp = anonymousRequest(t, http.MethodGet, fileShareURL+"/files/"+insideID+"/preview", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusGone {
		t.Fatalf("trashed shared preview status = %d, want %d", resp.StatusCode, http.StatusGone)
	}
	restoreResp := requestWithCookie(t, h, http.MethodPost, "/api/trash/files/"+insideID+"/restore", "", aliceCookie)
	restoreResp.Body.Close()
	if restoreResp.StatusCode != http.StatusOK {
		t.Fatalf("restore shared file status = %d, want %d", restoreResp.StatusCode, http.StatusOK)
	}

	revokeResp := deleteWithCookie(t, h, "/api/share-links/"+fileShare.ID, aliceCookie)
	revokeResp.Body.Close()
	if revokeResp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke Share Link status = %d, want %d", revokeResp.StatusCode, http.StatusNoContent)
	}
	resp = anonymousRequest(t, http.MethodGet, fileShareURL+"/files/"+insideID+"/preview", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("revoked shared preview status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// The share page renders media and PDFs in place, so shared downloads honor
// ?disposition=inline — but only for the safe allowlist. Types that could
// execute script in our origin (HTML, SVG) always come back as attachments,
// no matter what disposition the request asks for.
func TestSharedDownloadInlineDispositionLimitedToSafeTypes(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)

	cases := []struct {
		name        string
		contentType string
		wantInline  bool
	}{
		{"photo.png", "image/png", true},
		{"clip.mp4", "video/mp4", true},
		{"voice.mp3", "audio/mpeg", true},
		{"doc.pdf", "application/pdf", true},
		{"logo.svg", "image/svg+xml", false},
		{"page.html", "text/html", false},
	}

	for _, tc := range cases {
		fileID := uploadTestFile(t, h, alice.RootFolderID, tc.name, tc.contentType, []byte("bytes of "+tc.name), aliceCookie)
		share := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
		token := tokenFromShareURL(t, share.URL, "")
		shareURL := h.URL("/api/share-links/" + url.PathEscape(token))

		resp := anonymousRequest(t, http.MethodGet, shareURL+"/files/"+fileID+"/download?disposition=inline", "")
		disposition := resp.Header.Get("Content-Disposition")
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: shared inline download status = %d, want %d", tc.name, resp.StatusCode, http.StatusOK)
		}
		wantPrefix := "attachment"
		if tc.wantInline {
			wantPrefix = "inline"
		}
		if !strings.HasPrefix(disposition, wantPrefix) {
			t.Fatalf("%s (%s): Content-Disposition = %q, want %s", tc.name, tc.contentType, disposition, wantPrefix)
		}
	}
}
