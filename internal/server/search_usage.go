package server

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
)

type searchResponse struct {
	Query   string       `json:"query"`
	Folders []folder     `json:"folders"`
	Files   []listedFile `json:"files"`
}

type storageUsageResponse struct {
	UsedBytes int64 `json:"used_bytes"`
}

func (a *App) handleSearch(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		respondError(w, http.StatusBadRequest, "search query is required")
		return
	}

	results, err := a.searchItems(r.Context(), currentUser.ID, query)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "search")
		return
	}
	respondJSON(w, http.StatusOK, results)
}

func (a *App) handleStorageUsage(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	usedBytes, err := a.usedBytes(r.Context(), currentUser.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read storage usage")
		return
	}
	respondJSON(w, http.StatusOK, storageUsageResponse{UsedBytes: usedBytes})
}

func (a *App) searchItems(ctx context.Context, userID, query string) (searchResponse, error) {
	pattern := escapeLikePattern(strings.ToLower(query))
	response := searchResponse{
		Query:   query,
		Folders: []folder{},
		Files:   []listedFile{},
	}

	folderRows, err := a.db.QueryContext(ctx, `
SELECT id, user_id, parent_id, name
FROM folders
WHERE user_id = ?
  AND parent_id IS NOT NULL
  AND deleted_at IS NULL
  AND lower(name) LIKE '%' || ? || '%' ESCAPE '\'
ORDER BY lower(name), name`,
		userID, pattern)
	if err != nil {
		return response, err
	}
	defer folderRows.Close()

	for folderRows.Next() {
		var found folder
		var parentID sql.NullString
		if err := folderRows.Scan(&found.ID, &found.UserID, &parentID, &found.Name); err != nil {
			return response, err
		}
		if parentID.Valid {
			found.ParentID = &parentID.String
		}
		response.Folders = append(response.Folders, found)
	}
	if err := folderRows.Err(); err != nil {
		return response, err
	}

	fileRows, err := a.db.QueryContext(ctx, `
SELECT files.id, files.folder_id, files.name, files.size_bytes, files.content_type, files.created_at, files.updated_at
FROM files
JOIN folders ON folders.id = files.folder_id AND folders.user_id = files.user_id
WHERE files.user_id = ?
  AND files.deleted_at IS NULL
  AND folders.deleted_at IS NULL
  AND lower(files.name) LIKE '%' || ? || '%' ESCAPE '\'
ORDER BY lower(files.name), files.name`,
		userID, pattern)
	if err != nil {
		return response, err
	}
	defer fileRows.Close()

	for fileRows.Next() {
		var found listedFile
		if err := fileRows.Scan(&found.ID, &found.FolderID, &found.Name, &found.SizeBytes, &found.ContentType, &found.CreatedAt, &found.UpdatedAt); err != nil {
			return response, err
		}
		response.Files = append(response.Files, found)
	}
	if err := fileRows.Err(); err != nil {
		return response, err
	}
	return response, nil
}

func (a *App) usedBytes(ctx context.Context, userID string) (int64, error) {
	var usedBytes sql.NullInt64
	err := a.db.QueryRowContext(ctx, `
SELECT SUM(size_bytes)
FROM files
WHERE user_id = ?`,
		userID,
	).Scan(&usedBytes)
	if err != nil {
		return 0, err
	}
	if !usedBytes.Valid {
		return 0, nil
	}
	return usedBytes.Int64, nil
}

func escapeLikePattern(value string) string {
	var builder strings.Builder
	for _, r := range value {
		switch r {
		case '\\', '%', '_':
			builder.WriteRune('\\')
		}
		builder.WriteRune(r)
	}
	return builder.String()
}
