package server_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

type paginatedListing struct {
	Folder         folderResponse   `json:"folder"`
	Folders        []folderResponse `json:"folders"`
	Files          []listedFileBody `json:"files"`
	Ancestors      []folderResponse `json:"ancestors"`
	NextFileCursor string           `json:"next_file_cursor"`
}

type listedFileBody struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// seedFiles inserts files directly — pagination tests need exact names and
// counts, and the upload flow is covered elsewhere.
func seedFiles(t *testing.T, h *testutil.Harness, folderID string, names []string) {
	t.Helper()
	var userID string
	if err := h.DB.QueryRow(`SELECT user_id FROM folders WHERE id = ?`, folderID).Scan(&userID); err != nil {
		t.Fatalf("query folder owner: %v", err)
	}
	for i, name := range names {
		if _, err := h.DB.Exec(
			`INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type)
			 VALUES (?, ?, ?, ?, 1, 'text/plain')`,
			"seed-file-"+name+"-"+string(rune('a'+i)), userID, folderID, name); err != nil {
			t.Fatalf("insert file %q: %v", name, err)
		}
	}
}

func getListing(t *testing.T, h *testutil.Harness, path string, cookie *http.Cookie) paginatedListing {
	t.Helper()
	resp := getWithCookie(t, h, path, cookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d; body %s", path, resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var listing paginatedListing
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return listing
}

func TestFolderListingPaginatesFilesWithKeysetCursor(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	cookie := loginUser(t, h, "admin", "correct horse battery staple")

	var rootID string
	if err := h.DB.QueryRow(`SELECT id FROM folders WHERE parent_id IS NULL`).Scan(&rootID); err != nil {
		t.Fatalf("query root folder: %v", err)
	}
	sub := createFolder(t, h, cookie, rootID, "photos")

	// Mixed case exercises the (lower(name), name) order: case-insensitive
	// first, exact name as the tiebreak.
	seedFiles(t, h, rootID, []string{"b.txt", "A.txt", "a.txt", "C.txt", "d.txt", "E.txt", "f.txt", "G.txt"})
	wantOrder := []string{"A.txt", "a.txt", "b.txt", "C.txt", "d.txt", "E.txt", "f.txt", "G.txt"}

	// Without a limit the folder fits one page: full listing, no cursor —
	// byte-for-byte the pre-pagination response.
	full := getListing(t, h, "/api/folders/"+rootID, cookie)
	if len(full.Files) != len(wantOrder) || full.NextFileCursor != "" {
		t.Fatalf("unpaged listing: %d files, cursor %q; want %d files and no cursor",
			len(full.Files), full.NextFileCursor, len(wantOrder))
	}

	// Walk pages of 3 and reassemble the folder.
	var got []string
	pages := 0
	pageCursor := ""
	for {
		path := "/api/folders/" + rootID + "?file_limit=3"
		if pageCursor != "" {
			path += "&file_cursor=" + url.QueryEscape(pageCursor)
		}
		listing := getListing(t, h, path, cookie)
		pages++
		if len(listing.Files) > 3 {
			t.Fatalf("page %d has %d files, want at most 3", pages, len(listing.Files))
		}
		if pages == 1 {
			// The first page carries the folder envelope the client needs...
			if listing.Folder.ID != rootID || len(listing.Folders) != 1 || listing.Folders[0].ID != sub.ID {
				t.Fatalf("first page envelope: folder %q with %d child folders; want %q with the seeded child",
					listing.Folder.ID, len(listing.Folders), rootID)
			}
		} else if len(listing.Folders) != 0 || len(listing.Ancestors) != 0 {
			// ...and cursor pages stay lean: the files window only.
			t.Fatalf("page %d repeats the envelope: %d folders, %d ancestors; want none",
				pages, len(listing.Folders), len(listing.Ancestors))
		}
		for _, f := range listing.Files {
			got = append(got, f.Name)
		}
		pageCursor = listing.NextFileCursor
		if pageCursor == "" {
			break
		}
	}
	if pages != 3 {
		t.Fatalf("page count = %d, want 3 (3+3+2)", pages)
	}
	if len(got) != len(wantOrder) {
		t.Fatalf("reassembled %d files, want %d: %v", len(got), len(wantOrder), got)
	}
	for i, name := range wantOrder {
		if got[i] != name {
			t.Fatalf("file %d = %q, want %q (full order %v)", i, got[i], name, got)
		}
	}
}

func TestFolderListingRejectsInvalidPageParams(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	cookie := loginUser(t, h, "admin", "correct horse battery staple")

	var rootID string
	if err := h.DB.QueryRow(`SELECT id FROM folders WHERE parent_id IS NULL`).Scan(&rootID); err != nil {
		t.Fatalf("query root folder: %v", err)
	}

	for _, path := range []string{
		"/api/folders/" + rootID + "?file_cursor=%25%25not-base64url",
		"/api/folders/" + rootID + "?file_limit=0",
		"/api/folders/" + rootID + "?file_limit=nope",
	} {
		resp := getWithCookie(t, h, path, cookie)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusBadRequest)
		}
	}
}

func TestSharedFolderListingPaginatesFiles(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	cookie := loginUser(t, h, "admin", "correct horse battery staple")

	var rootID string
	if err := h.DB.QueryRow(`SELECT id FROM folders WHERE parent_id IS NULL`).Scan(&rootID); err != nil {
		t.Fatalf("query root folder: %v", err)
	}
	docs := createFolder(t, h, cookie, rootID, "docs")
	seedFiles(t, h, docs.ID, []string{"one.txt", "two.txt", "three.txt", "four.txt", "five.txt"})
	wantOrder := []string{"five.txt", "four.txt", "one.txt", "three.txt", "two.txt"}

	share := createShareLink(t, h, "/api/folders/"+docs.ID+"/share-links", cookie)
	token := tokenFromShareURL(t, share.URL, "")

	// The anonymous resolve endpoint serves the first page...
	var got []string
	first := getSharedListing(t, h, "/api/share-links/"+url.PathEscape(token)+"?file_limit=2")
	for _, f := range first.Files {
		got = append(got, f.Name)
	}
	// ...and the folder listing endpoint serves the rest via the cursor.
	pageCursor := first.NextFileCursor
	for pageCursor != "" {
		listing := getSharedListing(t, h,
			"/api/share-links/"+url.PathEscape(token)+"/folders/"+docs.ID+
				"?file_limit=2&file_cursor="+url.QueryEscape(pageCursor))
		for _, f := range listing.Files {
			got = append(got, f.Name)
		}
		pageCursor = listing.NextFileCursor
	}

	if len(got) != len(wantOrder) {
		t.Fatalf("reassembled %d files, want %d: %v", len(got), len(wantOrder), got)
	}
	for i, name := range wantOrder {
		if got[i] != name {
			t.Fatalf("file %d = %q, want %q (full order %v)", i, got[i], name, got)
		}
	}
}

type sharedListingBody struct {
	Files          []listedFileBody `json:"files"`
	NextFileCursor string           `json:"next_file_cursor"`
}

func getSharedListing(t *testing.T, h *testutil.Harness, path string) sharedListingBody {
	t.Helper()
	resp, err := h.Client().Get(h.URL(path))
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s status = %d, want %d; body %s", path, resp.StatusCode, http.StatusOK, readBody(t, resp))
	}
	var body sharedListingBody
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return body
}
