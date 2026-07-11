package server_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/shivsarthak/holdfast/internal/testutil"
)

// Benchmarks backing the README claim "stays fast even with lots of files".
// Each seeds the database directly, then measures real HTTP requests:
//
//	go test ./internal/server -bench BenchmarkScale -run '^$' -benchtime 50x
//
// Listing a fixed-size folder should stay flat as the total file count grows;
// listing one huge folder and searching scale with the row counts they touch.

type benchEnv struct {
	h      *testutil.Harness
	cookie *http.Cookie
	rootID string
}

func newBenchEnv(b *testing.B) *benchEnv {
	b.Helper()
	h := testutil.NewHarness(b)

	resp, err := h.Client().Post(h.URL("/api/bootstrap"), "application/json",
		strings.NewReader(`{"username":"admin","password":"benchmark password"}`))
	if err != nil {
		b.Fatalf("bootstrap: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		b.Fatalf("bootstrap status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	resp, err = h.Client().Post(h.URL("/api/login"), "application/json",
		strings.NewReader(`{"username":"admin","password":"benchmark password"}`))
	if err != nil {
		b.Fatalf("login: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b.Fatalf("login status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if len(resp.Cookies()) == 0 {
		b.Fatal("login set no session cookie")
	}
	env := &benchEnv{h: h, cookie: resp.Cookies()[0]}

	if err := h.DB.QueryRow(`SELECT id FROM folders WHERE parent_id IS NULL`).Scan(&env.rootID); err != nil {
		b.Fatalf("query root folder: %v", err)
	}
	return env
}

// seedFolder creates a folder under root and fills it with count files.
func (env *benchEnv) seedFolder(b *testing.B, name string, count int) string {
	b.Helper()
	var userID string
	if err := env.h.DB.QueryRow(`SELECT id FROM users`).Scan(&userID); err != nil {
		b.Fatalf("query user: %v", err)
	}

	tx, err := env.h.DB.Begin()
	if err != nil {
		b.Fatalf("begin seed tx: %v", err)
	}
	defer tx.Rollback()

	folderID := fmt.Sprintf("bench-folder-%s", name)
	if _, err := tx.Exec(
		`INSERT INTO folders (id, user_id, parent_id, name) VALUES (?, ?, ?, ?)`,
		folderID, userID, env.rootID, name); err != nil {
		b.Fatalf("insert folder %s: %v", name, err)
	}

	stmt, err := tx.Prepare(
		`INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type)
		 VALUES (?, ?, ?, ?, ?, 'application/octet-stream')`)
	if err != nil {
		b.Fatalf("prepare file insert: %v", err)
	}
	defer stmt.Close()
	for i := 0; i < count; i++ {
		id := fmt.Sprintf("bench-file-%s-%06d", name, i)
		if _, err := stmt.Exec(id, userID, folderID, fmt.Sprintf("file-%06d.bin", i), 1024); err != nil {
			b.Fatalf("insert file %d in %s: %v", i, name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		b.Fatalf("commit seed tx: %v", err)
	}
	return folderID
}

// seedBulk spreads count files across sibling folders of 500 files each,
// simulating a well-organized tree that has grown large overall.
func (env *benchEnv) seedBulk(b *testing.B, count int) {
	b.Helper()
	const perFolder = 500
	for i := 0; count > 0; i++ {
		n := min(count, perFolder)
		env.seedFolder(b, fmt.Sprintf("bulk-%04d", i), n)
		count -= n
	}
}

func (env *benchEnv) get(b *testing.B, path string) {
	b.Helper()
	req, err := http.NewRequest(http.MethodGet, env.h.URL(path), nil)
	if err != nil {
		b.Fatalf("build request: %v", err)
	}
	req.AddCookie(env.cookie)
	resp, err := env.h.Client().Do(req)
	if err != nil {
		b.Fatalf("GET %s: %v", path, err)
	}
	n, _ := io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b.Fatalf("GET %s status = %d, want %d", path, resp.StatusCode, http.StatusOK)
	}
	b.ReportMetric(float64(n), "resp-bytes")
}

// BenchmarkScaleListFixedFolder lists a 200-file folder while the total
// number of files in the database grows. This is the README claim: per-folder
// listing should stay flat regardless of how much else the instance holds.
func BenchmarkScaleListFixedFolder(b *testing.B) {
	for _, total := range []int{1_000, 10_000, 100_000} {
		b.Run(fmt.Sprintf("total=%d", total), func(b *testing.B) {
			env := newBenchEnv(b)
			target := env.seedFolder(b, "target", 200)
			env.seedBulk(b, total-200)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				env.get(b, "/api/folders/"+target)
			}
		})
	}
}

// BenchmarkScaleListHugeFolder lists a single folder that itself contains
// every file. There is no pagination, so this measures the worst case the
// claim has to survive: one giant unorganized folder.
func BenchmarkScaleListHugeFolder(b *testing.B) {
	for _, count := range []int{1_000, 10_000, 100_000} {
		b.Run(fmt.Sprintf("files=%d", count), func(b *testing.B) {
			env := newBenchEnv(b)
			target := env.seedFolder(b, "huge", count)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				env.get(b, "/api/folders/"+target)
			}
		})
	}
}

// BenchmarkScaleSearch searches for a term matching exactly one file while
// the total file count grows. The LIKE '%q%' pattern cannot seek an index,
// so this measures how the scan cost grows with library size.
func BenchmarkScaleSearch(b *testing.B) {
	for _, total := range []int{1_000, 10_000, 100_000} {
		b.Run(fmt.Sprintf("total=%d", total), func(b *testing.B) {
			env := newBenchEnv(b)
			env.seedBulk(b, total)
			needleFolder := env.seedFolder(b, "needle-home", 0)
			var userID string
			if err := env.h.DB.QueryRow(`SELECT id FROM users`).Scan(&userID); err != nil {
				b.Fatalf("query user: %v", err)
			}
			if _, err := env.h.DB.Exec(
				`INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type)
				 VALUES ('bench-needle', ?, ?, 'quarterly-needle-report.pdf', 1024, 'application/pdf')`,
				userID, needleFolder); err != nil {
				b.Fatalf("insert needle: %v", err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				env.get(b, "/api/search?q=needle")
			}
		})
	}
}

// TestScaleSearchFindsNeedle guards the benchmark against silently measuring
// an empty result set.
func TestScaleSearchFindsNeedle(t *testing.T) {
	h := testutil.NewHarness(t)
	resp := postJSON(t, h, "/api/bootstrap", `{"username":"admin","password":"benchmark password"}`, nil)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()

	resp = postJSON(t, h, "/api/login", `{"username":"admin","password":"benchmark password"}`, nil)
	defer resp.Body.Close()
	cookie := resp.Cookies()[0]

	var userID, rootID string
	if err := h.DB.QueryRow(`SELECT id FROM users`).Scan(&userID); err != nil {
		t.Fatalf("query user: %v", err)
	}
	if err := h.DB.QueryRow(`SELECT id FROM folders WHERE parent_id IS NULL`).Scan(&rootID); err != nil {
		t.Fatalf("query root: %v", err)
	}
	if _, err := h.DB.Exec(
		`INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type)
		 VALUES ('needle-file', ?, ?, 'quarterly-needle-report.pdf', 1024, 'application/pdf')`,
		userID, rootID); err != nil {
		t.Fatalf("insert needle: %v", err)
	}

	searchResp := getWithCookie(t, h, "/api/search?q=needle", cookie)
	defer searchResp.Body.Close()
	if searchResp.StatusCode != http.StatusOK {
		t.Fatalf("search status = %d, want %d", searchResp.StatusCode, http.StatusOK)
	}
	var body struct {
		Files []struct {
			Name string `json:"name"`
		} `json:"files"`
	}
	if err := json.NewDecoder(searchResp.Body).Decode(&body); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(body.Files) != 1 || body.Files[0].Name != "quarterly-needle-report.pdf" {
		t.Fatalf("search results = %+v, want exactly the needle file", body.Files)
	}
}
