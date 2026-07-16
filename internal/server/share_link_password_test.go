package server_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// A password-protected file link answers 401 anonymously until the visitor
// trades the correct password for an unlock cookie; changing the password
// invalidates outstanding cookies, and removing it opens the link again.
func TestFileShareLinkPasswordGateUnlockChangeAndRemove(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	body := []byte("locked report bytes")
	fileID := uploadTestFile(t, h, alice.RootFolderID, "report.txt", "text/plain", body, aliceCookie)

	resp := postJSON(t, h, "/api/files/"+fileID+"/share-links", `{"label":"locked","password":"open sesame"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create protected Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var created shareLinkCreatePayload
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode protected Share Link: %v", err)
	}
	if !created.ShareLink.PasswordProtected {
		t.Fatalf("created Share Link = %#v, want password_protected", created.ShareLink)
	}

	// Only an Argon2id hash is stored, never the plaintext.
	var storedHash string
	if err := h.DB.QueryRow("SELECT password_hash FROM share_links WHERE id = ?", created.ShareLink.ID).Scan(&storedHash); err != nil {
		t.Fatalf("query Share Link password hash: %v", err)
	}
	if !strings.HasPrefix(storedHash, "$argon2id$") || strings.Contains(storedHash, "open sesame") {
		t.Fatalf("stored password hash = %q, want an Argon2id hash", storedHash)
	}

	token := tokenFromShareURL(t, created.ShareLink.URL, "")
	apiShareURL := h.URL("/api/share-links/" + url.PathEscape(token))

	// Every anonymous endpoint is gated until the password gate is passed.
	for _, path := range []string{apiShareURL, apiShareURL + "/download", apiShareURL + "/files/" + fileID + "/download", apiShareURL + "/files/" + fileID + "/preview"} {
		resp := anonymousRequest(t, http.MethodGet, path, "")
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("locked GET %s status = %d, want %d; body %s", path, resp.StatusCode, http.StatusUnauthorized, readBody(t, resp))
		}
	}

	// A wrong or missing password does not unlock.
	resp = anonymousRequest(t, http.MethodPost, apiShareURL+"/unlock", `{"password":"wrong"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || len(resp.Cookies()) != 0 {
		t.Fatalf("wrong-password unlock status/cookies = %d/%d, want %d and no cookie", resp.StatusCode, len(resp.Cookies()), http.StatusUnauthorized)
	}
	resp = anonymousRequest(t, http.MethodPost, apiShareURL+"/unlock", `{"password":""}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("empty-password unlock status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	unlockCookie := unlockShareLink(t, apiShareURL, "open sesame")
	resolved := resolveSharedFileWithCookie(t, apiShareURL, unlockCookie)
	if resolved.File.ID != fileID || resolved.File.Name != "report.txt" {
		t.Fatalf("unlocked resolve = %#v, want report.txt", resolved.File)
	}
	assertDownloadBytesWithCookie(t, apiShareURL+"/download", unlockCookie, body)

	// The unlock cookie must be a digest, not the password or the stored hash.
	if unlockCookie.Value == "open sesame" || unlockCookie.Value == storedHash || len(unlockCookie.Value) != 64 {
		t.Fatalf("unlock cookie value = %q, want an opaque 64-char digest", unlockCookie.Value)
	}
	if !unlockCookie.HttpOnly {
		t.Fatalf("unlock cookie = %#v, want HttpOnly", unlockCookie)
	}

	// The cookie is bound to the current password: changing it locks old
	// visitors out until they enter the new one.
	resp = requestWithCookie(t, h, http.MethodPut, "/api/share-links/"+created.ShareLink.ID+"/password", `{"password":"new phrase"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("change Share Link password status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	resp = requestWithShareCookie(t, http.MethodGet, apiShareURL, unlockCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("stale unlock cookie status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
	resp = anonymousRequest(t, http.MethodPost, apiShareURL+"/unlock", `{"password":"open sesame"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password after change status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
	newCookie := unlockShareLink(t, apiShareURL, "new phrase")
	assertDownloadBytesWithCookie(t, apiShareURL+"/download", newCookie, body)

	// Removing the password opens the link for everyone again.
	resp = requestWithCookie(t, h, http.MethodPut, "/api/share-links/"+created.ShareLink.ID+"/password", `{"password":""}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("remove Share Link password status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	assertAnonymousDownloadBytes(t, apiShareURL+"/download", body)

	links := listShareLinks(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)
	if len(links) != 1 || links[0].PasswordProtected {
		t.Fatalf("listed links after removal = %#v, want one open link", links)
	}
}

// The folder flavor: browse, subfolder listing, scoped downloads, and previews
// all sit behind the same gate, and owner listings surface the flag.
func TestFolderShareLinkPasswordGateAndListingsFlag(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	docs := createTestFolder(t, h, alice.RootFolderID, "Docs", aliceCookie)
	child := createTestFolder(t, h, docs.ID, "Child", aliceCookie)
	childFileID := uploadTestFile(t, h, child.ID, "child.txt", "text/plain", []byte("child bytes"), aliceCookie)

	resp := postJSON(t, h, "/api/folders/"+docs.ID+"/share-links", `{"password":"folder secret"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create protected folder Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var created shareLinkCreatePayload
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode protected folder Share Link: %v", err)
	}
	token := tokenFromShareURL(t, created.ShareLink.URL, "")
	apiShareURL := h.URL("/api/share-links/" + url.PathEscape(token))

	for _, path := range []string{apiShareURL, apiShareURL + "/folders/" + child.ID, apiShareURL + "/files/" + childFileID + "/download"} {
		resp := anonymousRequest(t, http.MethodGet, path, "")
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("locked folder GET %s status = %d, want %d", path, resp.StatusCode, http.StatusUnauthorized)
		}
	}

	unlockCookie := unlockShareLink(t, apiShareURL, "folder secret")
	resp = requestWithShareCookie(t, http.MethodGet, apiShareURL, unlockCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unlocked folder resolve status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var listed sharedFolderPayload
	if err := json.NewDecoder(resp.Body).Decode(&listed); err != nil {
		t.Fatalf("decode unlocked folder response: %v", err)
	}
	if listed.Folder.ID != docs.ID || len(listed.Folders) != 1 {
		t.Fatalf("unlocked folder listing = %#v, want Docs with Child", listed)
	}
	resp = requestWithShareCookie(t, http.MethodGet, apiShareURL+"/folders/"+child.ID, unlockCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unlocked subfolder status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	assertDownloadBytesWithCookie(t, apiShareURL+"/files/"+childFileID+"/download", unlockCookie, []byte("child bytes"))

	// Owner listings mark protected links so the UI can badge them.
	open := createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie)
	protectedByID := map[string]bool{}
	for _, link := range listShareLinks(t, h, "/api/folders/"+docs.ID+"/share-links", aliceCookie) {
		protectedByID[link.ID] = link.PasswordProtected
	}
	if !protectedByID[created.ShareLink.ID] || protectedByID[open.ID] {
		t.Fatalf("listed password flags = %#v, want only the protected link flagged", protectedByID)
	}
	ownedProtectedByID := map[string]bool{}
	for _, link := range listAllShareLinks(t, h, aliceCookie) {
		ownedProtectedByID[link.ID] = link.PasswordProtected
	}
	if !ownedProtectedByID[created.ShareLink.ID] || ownedProtectedByID[open.ID] {
		t.Fatalf("owned password flags = %#v, want only the protected link flagged", ownedProtectedByID)
	}
}

func TestSetShareLinkPasswordValidationAndAuth(t *testing.T) {
	h, alice, aliceCookie := setupAlice(t)
	fileID := uploadTestFile(t, h, alice.RootFolderID, "notes.txt", "text/plain", []byte("notes bytes"), aliceCookie)
	share := createShareLink(t, h, "/api/files/"+fileID+"/share-links", aliceCookie)

	// Anonymous callers cannot manage passwords.
	resp := requestWithCookie(t, h, http.MethodPut, "/api/share-links/"+share.ID+"/password", `{"password":"x"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anonymous set password status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}

	// Another user cannot manage someone else's link.
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	resp = requestWithCookie(t, h, http.MethodPut, "/api/share-links/"+share.ID+"/password", `{"password":"x"}`, adminCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("other user's set password status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}

	// Overlong passwords are rejected on create and on update.
	long := strings.Repeat("x", 129)
	resp = postJSON(t, h, "/api/files/"+fileID+"/share-links", `{"password":"`+long+`"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("overlong create password status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	resp = requestWithCookie(t, h, http.MethodPut, "/api/share-links/"+share.ID+"/password", `{"password":"`+long+`"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("overlong update password status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	// Unlocking an open link is a no-op success and never sets a cookie.
	token := tokenFromShareURL(t, share.URL, "")
	resp = anonymousRequest(t, http.MethodPost, h.URL("/api/share-links/"+url.PathEscape(token)+"/unlock"), `{"password":"anything"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent || len(resp.Cookies()) != 0 {
		t.Fatalf("unlock open link status/cookies = %d/%d, want %d and no cookie", resp.StatusCode, len(resp.Cookies()), http.StatusNoContent)
	}

	// A revoked link cannot be unlocked or repassworded.
	resp = deleteWithCookie(t, h, "/api/share-links/"+share.ID, aliceCookie)
	resp.Body.Close()
	resp = anonymousRequest(t, http.MethodPost, h.URL("/api/share-links/"+url.PathEscape(token)+"/unlock"), `{"password":"anything"}`)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unlock revoked link status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	resp = requestWithCookie(t, h, http.MethodPut, "/api/share-links/"+share.ID+"/password", `{"password":"x"}`, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("set password on revoked link status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// unlockShareLink trades the password for the link's unlock cookie.
func unlockShareLink(t *testing.T, apiShareURL, password string) *http.Cookie {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"password": password})
	if err != nil {
		t.Fatalf("marshal unlock payload: %v", err)
	}
	resp := anonymousRequest(t, http.MethodPost, apiShareURL+"/unlock", string(payload))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("unlock Share Link status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	for _, cookie := range resp.Cookies() {
		if strings.HasPrefix(cookie.Name, "holdfast_share_unlock_") {
			return cookie
		}
	}
	t.Fatalf("unlock response cookies = %#v, want a holdfast_share_unlock_* cookie", resp.Cookies())
	return nil
}

// requestWithShareCookie is anonymousRequest plus the unlock cookie — the
// harness URL is plain http, so the Secure cookie is attached by hand rather
// than through a jar.
func requestWithShareCookie(t *testing.T, method, linkURL string, cookie *http.Cookie) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, linkURL, nil)
	if err != nil {
		t.Fatalf("NewRequest %s %s: %v", method, linkURL, err)
	}
	req.AddCookie(&http.Cookie{Name: cookie.Name, Value: cookie.Value})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s with unlock cookie: %v", method, linkURL, err)
	}
	return resp
}

func resolveSharedFileWithCookie(t *testing.T, linkURL string, cookie *http.Cookie) sharedFilePayload {
	t.Helper()
	resp := requestWithShareCookie(t, http.MethodGet, linkURL, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unlocked resolve status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var payload sharedFilePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode unlocked shared file response: %v", err)
	}
	return payload
}

func assertDownloadBytesWithCookie(t *testing.T, linkURL string, cookie *http.Cookie, want []byte) {
	t.Helper()
	resp := requestWithShareCookie(t, http.MethodGet, linkURL, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unlocked download status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	body := readBody(t, resp)
	if body != string(want) {
		t.Fatalf("unlocked download bytes = %q, want %q", body, want)
	}
}
