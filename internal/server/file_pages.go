package server

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Folder listings page through files with a keyset cursor over
// (lower(name), name) — the exact order files_folder_name_idx stores, so every
// page is a single index walk no matter how large the folder is or how deep
// the page sits. Folders that fit in one page respond exactly as before:
// everything in one response, no cursor. The default keeps each response
// around 100 KB — small enough that the browser parses it without a visible
// pause while the remaining pages stream in behind the first paint.
const defaultFilePageSize = 500
const maxFilePageSize = 1000

// fileCursor marks the last file of a page. The pair is unique within a
// folder (sibling names are unique; the exact name breaks ties between
// case-insensitive duplicates), so resuming after it never skips or repeats.
// NameLower carries SQLite's lower(name) verbatim — SQLite lowercases ASCII
// only, so recomputing it in Go would disagree on non-ASCII names and land
// the next page in the wrong spot.
type fileCursor struct {
	NameLower string `json:"n"`
	Name      string `json:"x"`
}

var errBadFileCursor = errors.New("invalid file cursor")

func encodeFileCursor(cursor fileCursor) string {
	raw, _ := json.Marshal(cursor)
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeFileCursor(raw string) (fileCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return fileCursor{}, errBadFileCursor
	}
	var cursor fileCursor
	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return fileCursor{}, errBadFileCursor
	}
	return cursor, nil
}

// filePageParams reads the optional file_cursor and file_limit query
// parameters. The limit exists so tests and clients can tune page size; it is
// clamped to (0, maxFilePageSize].
func filePageParams(r *http.Request) (*fileCursor, int, error) {
	limit := defaultFilePageSize
	if raw := r.URL.Query().Get("file_limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return nil, 0, errBadFileCursor
		}
		limit = min(parsed, maxFilePageSize)
	}
	raw := strings.TrimSpace(r.URL.Query().Get("file_cursor"))
	if raw == "" {
		return nil, limit, nil
	}
	cursor, err := decodeFileCursor(raw)
	if err != nil {
		return nil, 0, err
	}
	return &cursor, limit, nil
}

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// listFilesPage returns one page of a folder's files ordered by
// (lower(name), name), and the cursor for the next page — "" when this page
// is the last.
func (a *App) listFilesPage(ctx context.Context, q querier, userID, folderID string, cursor *fileCursor, limit int) ([]fileRecord, string, error) {
	query := `
SELECT id, user_id, folder_id, name, lower(name), size_bytes, content_type, created_at, updated_at
FROM files
WHERE user_id = ? AND folder_id = ? AND deleted_at IS NULL`
	args := []any{userID, folderID}
	if cursor != nil {
		// This means (lower(name), name) > (cursor.NameLower, cursor.Name),
		// but neither a row-value comparison nor a plain OR seeks
		// files_folder_name_idx when the values are bound parameters — both
		// scan the folder from the top. The redundant `lower(name) >= ?`
		// range term is what gives the planner a seek bound; the OR then only
		// filters within the ties.
		query += `
  AND lower(name) >= ? AND (lower(name) > ? OR name > ?)`
		args = append(args, cursor.NameLower, cursor.NameLower, cursor.Name)
	}
	// One extra row tells us whether a next page exists without a second query.
	query += `
ORDER BY lower(name), name
LIMIT ?`
	args = append(args, limit+1)

	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	files := []fileRecord{}
	nameLowers := []string{}
	for rows.Next() {
		var file fileRecord
		var nameLower string
		if err := rows.Scan(&file.ID, &file.UserID, &file.FolderID, &file.Name, &nameLower, &file.SizeBytes, &file.ContentType, &file.CreatedAt, &file.UpdatedAt); err != nil {
			return nil, "", err
		}
		files = append(files, file)
		nameLowers = append(nameLowers, nameLower)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(files) > limit {
		files = files[:limit]
		nextCursor = encodeFileCursor(fileCursor{NameLower: nameLowers[limit-1], Name: files[limit-1].Name})
	}
	return files, nextCursor, nil
}
