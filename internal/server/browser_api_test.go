package server_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

// The file-browser dashboard needs two things the earlier API didn't surface to
// a plain User: the id of their own root folder (to open the browser there) and
// the ancestor chain of a folder (to render a breadcrumb trail on a cold load).
// These tests pin both to the HTTP contract.

type sessionEnvelope struct {
	User struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Role     string `json:"role"`
	} `json:"user"`
	RootFolderID string `json:"root_folder_id"`
}

type folderListingWithAncestors struct {
	Folder    folderResponse   `json:"folder"`
	Folders   []folderResponse `json:"folders"`
	Files     []any            `json:"files"`
	Ancestors []folderResponse `json:"ancestors"`
}

func TestLoginAndSessionExposeRootFolderID(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")

	// Login returns the root folder id...
	resp := postJSON(t, h, "/api/login", `{"username":"alice","password":"alice password"}`, nil)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var loginBody sessionEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&loginBody); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	if loginBody.RootFolderID != alice.RootFolderID {
		t.Fatalf("login root_folder_id = %q, want %q", loginBody.RootFolderID, alice.RootFolderID)
	}

	// ...and so does /api/session for the same principal.
	aliceCookie := loginUser(t, h, "alice", "alice password")
	sessionResp := getWithCookie(t, h, "/api/session", aliceCookie)
	defer sessionResp.Body.Close()
	if sessionResp.StatusCode != http.StatusOK {
		t.Fatalf("session status = %d, want %d; body %s", sessionResp.StatusCode, http.StatusOK, readBody(t, sessionResp))
	}
	var sessionBody sessionEnvelope
	if err := json.NewDecoder(sessionResp.Body).Decode(&sessionBody); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if sessionBody.User.Username != "alice" {
		t.Fatalf("session user = %q, want alice", sessionBody.User.Username)
	}
	if sessionBody.RootFolderID != alice.RootFolderID {
		t.Fatalf("session root_folder_id = %q, want %q", sessionBody.RootFolderID, alice.RootFolderID)
	}
}

func TestFolderListingReturnsAncestorChain(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	docs := createFolder(t, h, aliceCookie, alice.RootFolderID, "Docs")
	specs := createFolder(t, h, aliceCookie, docs.ID, "Specs")

	// The root folder has no ancestors.
	rootListing := listFolder(t, h, aliceCookie, alice.RootFolderID)
	if len(rootListing.Ancestors) != 0 {
		t.Fatalf("root ancestors = %#v, want empty", rootListing.Ancestors)
	}

	// A nested folder reports its chain from the root down to its parent,
	// root first, excluding the folder itself.
	specsListing := listFolder(t, h, aliceCookie, specs.ID)
	if specsListing.Folder.ID != specs.ID {
		t.Fatalf("listing folder id = %q, want %q", specsListing.Folder.ID, specs.ID)
	}
	if len(specsListing.Ancestors) != 2 {
		t.Fatalf("Specs ancestors length = %d, want 2 (root, Docs); got %#v", len(specsListing.Ancestors), specsListing.Ancestors)
	}
	if specsListing.Ancestors[0].ID != alice.RootFolderID || specsListing.Ancestors[0].ParentID != nil {
		t.Fatalf("first ancestor = %#v, want root %q", specsListing.Ancestors[0], alice.RootFolderID)
	}
	if specsListing.Ancestors[1].ID != docs.ID || specsListing.Ancestors[1].Name != "Docs" {
		t.Fatalf("second ancestor = %#v, want Docs %q", specsListing.Ancestors[1], docs.ID)
	}
}

func createFolder(t *testing.T, h *testutil.Harness, cookie *http.Cookie, parentID, name string) folderResponse {
	t.Helper()
	resp := postJSON(t, h, "/api/folders/"+parentID+"/folders", `{"name":"`+name+`"}`, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create folder %q status = %d, want %d; body %s", name, resp.StatusCode, http.StatusCreated, readBody(t, resp))
	}
	var payload struct {
		Folder folderResponse `json:"folder"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode create folder %q: %v", name, err)
	}
	return payload.Folder
}

func listFolder(t *testing.T, h *testutil.Harness, cookie *http.Cookie, folderID string) folderListingWithAncestors {
	t.Helper()
	resp := getWithCookie(t, h, "/api/folders/"+folderID, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list folder status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var listing folderListingWithAncestors
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		t.Fatalf("decode folder listing: %v", err)
	}
	return listing
}
