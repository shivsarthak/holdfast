package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type folderContentsResponse struct {
	Folder  folder       `json:"folder"`
	Folders []folder     `json:"folders"`
	Files   []listedFile `json:"files"`
	// Ancestors is the chain from the user's root down to this folder's parent
	// (root first), excluding the folder itself. It lets the client render a
	// breadcrumb trail on a cold load (e.g. a deep link) without walking the
	// tree one request at a time.
	Ancestors []folder `json:"ancestors"`
	// The listed children that carry at least one active Share Link, so the
	// browser can badge them. Only direct shares count — items inside a shared
	// folder are reachable through its link but aren't flagged themselves.
	SharedFolderIDs []string `json:"shared_folder_ids"`
	SharedFileIDs   []string `json:"shared_file_ids"`
	// Set when the folder holds more files than one page: pass it back as
	// ?file_cursor= to fetch the following files. Folders, ancestors, and
	// share ids are complete on every page; only files are windowed.
	NextFileCursor string `json:"next_file_cursor,omitempty"`
}

type listedFile struct {
	ID          string `json:"id"`
	FolderID    string `json:"folder_id"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type createFolderRequest struct {
	Name string `json:"name"`
}

func (a *App) handleGetFolder(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	folderID := strings.TrimSpace(r.PathValue("id"))
	if folderID == "" {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}

	cursor, pageLimit, err := filePageParams(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid file cursor")
		return
	}

	found, err := a.readOwnedFolder(r.Context(), a.db, currentUser.ID, folderID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read folder")
		return
	}

	filePage, nextFileCursor, err := a.listFilesPage(r.Context(), a.db, currentUser.ID, folderID, cursor, pageLimit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list folder")
		return
	}
	childFiles := make([]listedFile, 0, len(filePage))
	for _, file := range filePage {
		childFiles = append(childFiles, listedFileFromRecord(file))
	}

	// Cursor pages carry only the files window (and its share marks): the
	// client already has the folder envelope from the first page, and
	// repeating child folders and ancestors on every page of a huge folder
	// would swell exactly the responses pagination exists to keep small.
	childFolders := []folder{}
	ancestors := []folder{}
	if cursor == nil {
		childFolders, err = a.listChildFolders(r.Context(), currentUser.ID, folderID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "list folder")
			return
		}
		ancestors, err = a.folderAncestors(r.Context(), currentUser.ID, folderID)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "list folder")
			return
		}
	}

	sharedFileIDs, sharedFolderIDs, err := a.activeShareTargets(r.Context(), currentUser.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list folder")
		return
	}
	sharedFolders := make([]string, 0)
	for _, child := range childFolders {
		if sharedFolderIDs[child.ID] {
			sharedFolders = append(sharedFolders, child.ID)
		}
	}
	sharedFiles := make([]string, 0)
	for _, child := range childFiles {
		if sharedFileIDs[child.ID] {
			sharedFiles = append(sharedFiles, child.ID)
		}
	}

	respondJSON(w, http.StatusOK, folderContentsResponse{
		Folder:          found,
		Folders:         childFolders,
		Files:           childFiles,
		Ancestors:       ancestors,
		SharedFolderIDs: sharedFolders,
		SharedFileIDs:   sharedFiles,
		NextFileCursor:  nextFileCursor,
	})
}

func (a *App) handleCreateFolder(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	parentID := strings.TrimSpace(r.PathValue("id"))
	if parentID == "" {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}

	var createRequest createFolderRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&createRequest); err != nil {
		respondError(w, http.StatusBadRequest, "invalid json")
		return
	}
	folderName, ok := normalizeFolderName(createRequest.Name)
	if !ok {
		respondError(w, http.StatusBadRequest, "folder name is invalid")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	created := folder{
		ID:       randomID(),
		UserID:   currentUser.ID,
		ParentID: &parentID,
		Name:     folderName,
	}

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "begin create folder")
		return
	}
	defer tx.Rollback()

	parentPath, err := a.folderDiskPath(r.Context(), tx, currentUser.ID, parentID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "resolve folder path")
		return
	}

	_, err = tx.ExecContext(r.Context(), `
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`,
		created.ID, created.UserID, parentID, created.Name, now, now)
	if err != nil {
		respondError(w, http.StatusConflict, "folder already exists")
		return
	}

	createdPath := filepath.Join(parentPath, created.Name)
	if err := os.Mkdir(createdPath, 0o750); err != nil {
		respondError(w, http.StatusInternalServerError, "create folder directory")
		return
	}

	if err := tx.Commit(); err != nil {
		_ = os.Remove(createdPath)
		respondError(w, http.StatusInternalServerError, "finish create folder")
		return
	}

	respondJSON(w, http.StatusCreated, map[string]folder{"folder": created})
}

type folderReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (a *App) readOwnedFolder(ctx context.Context, reader folderReader, userID, folderID string) (folder, error) {
	var found folder
	var parentID sql.NullString
	err := reader.QueryRowContext(ctx, `
SELECT id, user_id, parent_id, name
FROM folders
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		folderID, userID,
	).Scan(&found.ID, &found.UserID, &parentID, &found.Name)
	if parentID.Valid {
		found.ParentID = &parentID.String
	}
	return found, err
}

// rootFolderID returns the id of the user's private root folder (the single
// folder row with no parent).
func (a *App) rootFolderID(ctx context.Context, userID string) (string, error) {
	var id string
	err := a.db.QueryRowContext(ctx, `
SELECT id FROM folders
WHERE user_id = ? AND parent_id IS NULL AND deleted_at IS NULL`,
		userID,
	).Scan(&id)
	return id, err
}

// folderAncestors returns the ancestor chain of folderID from the root down to
// its immediate parent (root first), excluding folderID itself. An empty slice
// means the folder is the root.
func (a *App) folderAncestors(ctx context.Context, userID, folderID string) ([]folder, error) {
	rows, err := a.db.QueryContext(ctx, `
WITH RECURSIVE ancestors(id, user_id, parent_id, name, depth) AS (
	SELECT id, user_id, parent_id, name, 0
	FROM folders
	WHERE id = ? AND user_id = ? AND deleted_at IS NULL
	UNION ALL
	SELECT folders.id, folders.user_id, folders.parent_id, folders.name, ancestors.depth + 1
	FROM folders
	JOIN ancestors ON folders.id = ancestors.parent_id
	WHERE folders.user_id = ? AND folders.deleted_at IS NULL
)
SELECT id, user_id, parent_id, name
FROM ancestors
WHERE depth > 0
ORDER BY depth DESC`,
		folderID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ancestors := []folder{}
	for rows.Next() {
		var ancestor folder
		var parentID sql.NullString
		if err := rows.Scan(&ancestor.ID, &ancestor.UserID, &parentID, &ancestor.Name); err != nil {
			return nil, err
		}
		if parentID.Valid {
			ancestor.ParentID = &parentID.String
		}
		ancestors = append(ancestors, ancestor)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ancestors, nil
}

func (a *App) listChildFolders(ctx context.Context, userID, parentID string) ([]folder, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, user_id, parent_id, name
FROM folders
WHERE user_id = ? AND parent_id = ? AND deleted_at IS NULL
ORDER BY lower(name), name`,
		userID, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	folders := []folder{}
	for rows.Next() {
		var child folder
		var childParentID sql.NullString
		if err := rows.Scan(&child.ID, &child.UserID, &childParentID, &child.Name); err != nil {
			return nil, err
		}
		if childParentID.Valid {
			child.ParentID = &childParentID.String
		}
		folders = append(folders, child)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return folders, nil
}

func (a *App) folderDiskPath(ctx context.Context, tx *sql.Tx, userID, folderID string) (string, error) {
	rows, err := tx.QueryContext(ctx, `
WITH RECURSIVE ancestors(id, parent_id, name, depth) AS (
	SELECT id, parent_id, name, 0
	FROM folders
	WHERE id = ? AND user_id = ? AND deleted_at IS NULL
	UNION ALL
	SELECT folders.id, folders.parent_id, folders.name, ancestors.depth + 1
	FROM folders
	JOIN ancestors ON folders.id = ancestors.parent_id
	WHERE folders.user_id = ? AND folders.deleted_at IS NULL
)
SELECT id, parent_id, name
FROM ancestors
ORDER BY depth DESC`,
		folderID, userID, userID)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	pathParts := []string{a.userRootPath(userID)}
	found := false
	rootFound := false
	for rows.Next() {
		found = true

		var id string
		var parentID sql.NullString
		var name string
		if err := rows.Scan(&id, &parentID, &name); err != nil {
			return "", err
		}
		if !parentID.Valid {
			rootFound = true
			continue
		}
		pathParts = append(pathParts, name)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if !found || !rootFound {
		return "", sql.ErrNoRows
	}
	return filepath.Join(pathParts...), nil
}

func normalizeFolderName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "", false
	}
	if strings.ContainsAny(name, `/\`+"\x00") {
		return "", false
	}
	return name, true
}
