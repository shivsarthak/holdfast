package server

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type trashedFile struct {
	ID          string `json:"id"`
	FolderID    string `json:"folder_id"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
	DeletedAt   string `json:"deleted_at"`
}

type trashedFolder struct {
	ID        string  `json:"id"`
	ParentID  *string `json:"parent_id"`
	Name      string  `json:"name"`
	DeletedAt string  `json:"deleted_at"`
}

type trashResponse struct {
	Files   []trashedFile   `json:"files"`
	Folders []trashedFolder `json:"folders"`
}

type trashItem struct {
	kind string
	id   string
}

const (
	trashItemFile   = "file"
	trashItemFolder = "folder"
)

var errOriginalLocationUnavailable = errors.New("original location unavailable")

func (a *App) handleDeleteFile(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	fileID := strings.TrimSpace(r.PathValue("id"))
	if fileID == "" {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}

	if err := a.softDeleteFile(r.Context(), currentUser.ID, fileID); err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "file not found")
		return
	} else if err != nil {
		respondError(w, http.StatusInternalServerError, "delete file")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleDeleteFolder(w http.ResponseWriter, r *http.Request) {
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

	if err := a.softDeleteFolder(r.Context(), currentUser.ID, folderID); err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	} else if err == errRootFolderOperation {
		respondError(w, http.StatusBadRequest, "root folder cannot be deleted")
		return
	} else if err != nil {
		respondError(w, http.StatusInternalServerError, "delete folder")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleListTrash(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	trash, err := a.listTrash(r.Context(), currentUser.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list trash")
		return
	}
	respondJSON(w, http.StatusOK, trash)
}

func (a *App) handleRestoreFile(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	fileID := strings.TrimSpace(r.PathValue("id"))
	restored, err := a.restoreFile(r.Context(), currentUser.ID, fileID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}
	if err == errOriginalLocationUnavailable {
		respondError(w, http.StatusConflict, "original location unavailable")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "restore file")
		return
	}
	respondJSON(w, http.StatusOK, map[string]fileRecord{"file": restored})
}

func (a *App) handleRestoreFolder(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	folderID := strings.TrimSpace(r.PathValue("id"))
	restored, err := a.restoreFolder(r.Context(), currentUser.ID, folderID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}
	if err == errOriginalLocationUnavailable {
		respondError(w, http.StatusConflict, "original location unavailable")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "restore folder")
		return
	}
	respondJSON(w, http.StatusOK, map[string]folder{"folder": restored})
}

func (a *App) handleEmptyTrash(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	items, err := a.topTrashItems(r.Context(), currentUser.ID, "")
	if err != nil {
		respondError(w, http.StatusInternalServerError, "empty trash")
		return
	}
	if err := a.permanentlyDeleteTrashItems(r.Context(), currentUser.ID, items); err != nil {
		respondError(w, http.StatusInternalServerError, "empty trash")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) softDeleteFile(ctx context.Context, userID, fileID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	file, err := a.readOwnedFile(ctx, tx, userID, fileID)
	if err != nil {
		return err
	}
	folderPath, err := a.folderDiskPath(ctx, tx, userID, file.FolderID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(a.userTrashPath(userID), 0o750); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
UPDATE files
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		now, now, fileID, userID); err != nil {
		return err
	}

	sourcePath := filepath.Join(folderPath, file.Name)
	trashPath := a.trashItemPath(userID, file.ID)
	if err := os.Rename(sourcePath, trashPath); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		_ = os.Rename(trashPath, sourcePath)
		return err
	}
	return nil
}

func (a *App) softDeleteFolder(ctx context.Context, userID, folderID string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	found, err := a.readOwnedFolder(ctx, tx, userID, folderID)
	if err != nil {
		return err
	}
	if found.ParentID == nil {
		return errRootFolderOperation
	}
	parentPath, err := a.folderDiskPath(ctx, tx, userID, *found.ParentID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(a.userTrashPath(userID), 0o750); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
WITH RECURSIVE subtree(id) AS (
	SELECT id
	FROM folders
	WHERE id = ? AND user_id = ? AND deleted_at IS NULL
	UNION ALL
	SELECT folders.id
	FROM folders
	JOIN subtree ON folders.parent_id = subtree.id
	WHERE folders.user_id = ? AND folders.deleted_at IS NULL
)
UPDATE folders
SET deleted_at = ?, updated_at = ?
WHERE user_id = ? AND id IN (SELECT id FROM subtree)`,
		folderID, userID, userID, now, now, userID); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, `
WITH RECURSIVE subtree(id) AS (
	SELECT id
	FROM folders
	WHERE id = ? AND user_id = ?
	UNION ALL
	SELECT folders.id
	FROM folders
	JOIN subtree ON folders.parent_id = subtree.id
	WHERE folders.user_id = ? AND folders.deleted_at = ?
)
UPDATE files
SET deleted_at = ?, updated_at = ?
WHERE user_id = ? AND folder_id IN (SELECT id FROM subtree) AND deleted_at IS NULL`,
		folderID, userID, userID, now, now, now, userID); err != nil {
		return err
	}

	sourcePath := filepath.Join(parentPath, found.Name)
	trashPath := a.trashItemPath(userID, found.ID)
	if err := os.Rename(sourcePath, trashPath); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		_ = os.Rename(trashPath, sourcePath)
		return err
	}
	return nil
}

func (a *App) listTrash(ctx context.Context, userID string) (trashResponse, error) {
	response := trashResponse{
		Files:   []trashedFile{},
		Folders: []trashedFolder{},
	}

	fileRows, err := a.db.QueryContext(ctx, `
SELECT files.id, files.folder_id, files.name, files.size_bytes, files.content_type, files.deleted_at
FROM files
JOIN folders ON folders.id = files.folder_id AND folders.user_id = files.user_id
WHERE files.user_id = ? AND files.deleted_at IS NOT NULL AND folders.deleted_at IS NULL
ORDER BY files.deleted_at DESC, lower(files.name), files.name`,
		userID)
	if err != nil {
		return response, err
	}
	defer fileRows.Close()

	for fileRows.Next() {
		var file trashedFile
		if err := fileRows.Scan(&file.ID, &file.FolderID, &file.Name, &file.SizeBytes, &file.ContentType, &file.DeletedAt); err != nil {
			return response, err
		}
		response.Files = append(response.Files, file)
	}
	if err := fileRows.Err(); err != nil {
		return response, err
	}

	folderRows, err := a.db.QueryContext(ctx, `
SELECT folders.id, folders.parent_id, folders.name, folders.deleted_at
FROM folders
JOIN folders AS parent ON parent.id = folders.parent_id AND parent.user_id = folders.user_id
WHERE folders.user_id = ?
  AND folders.parent_id IS NOT NULL
  AND folders.deleted_at IS NOT NULL
  AND parent.deleted_at IS NULL
ORDER BY folders.deleted_at DESC, lower(folders.name), folders.name`,
		userID)
	if err != nil {
		return response, err
	}
	defer folderRows.Close()

	for folderRows.Next() {
		var listed trashedFolder
		var parentID sql.NullString
		if err := folderRows.Scan(&listed.ID, &parentID, &listed.Name, &listed.DeletedAt); err != nil {
			return response, err
		}
		if parentID.Valid {
			listed.ParentID = &parentID.String
		}
		response.Folders = append(response.Folders, listed)
	}
	return response, folderRows.Err()
}

func (a *App) restoreFile(ctx context.Context, userID, fileID string) (fileRecord, error) {
	if strings.TrimSpace(fileID) == "" {
		return fileRecord{}, sql.ErrNoRows
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fileRecord{}, err
	}
	defer tx.Rollback()

	file, err := a.readTrashedFile(ctx, tx, userID, fileID)
	if err != nil {
		return fileRecord{}, err
	}
	folderPath, err := a.folderDiskPath(ctx, tx, userID, file.FolderID)
	if err == sql.ErrNoRows {
		return fileRecord{}, errOriginalLocationUnavailable
	}
	if err != nil {
		return fileRecord{}, err
	}

	finalName, err := a.availableFileName(ctx, tx, userID, file.FolderID, folderPath, file.Name)
	if err != nil {
		return fileRecord{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `
UPDATE files
SET name = ?, deleted_at = NULL, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		finalName, now, file.ID, userID); err != nil {
		return fileRecord{}, err
	}

	sourcePath := a.trashItemPath(userID, file.ID)
	targetPath := filepath.Join(folderPath, finalName)
	if err := os.Rename(sourcePath, targetPath); err != nil {
		return fileRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = os.Rename(targetPath, sourcePath)
		return fileRecord{}, err
	}

	file.Name = finalName
	return file, nil
}

func (a *App) restoreFolder(ctx context.Context, userID, folderID string) (folder, error) {
	if strings.TrimSpace(folderID) == "" {
		return folder{}, sql.ErrNoRows
	}
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return folder{}, err
	}
	defer tx.Rollback()

	found, deletedAt, err := a.readTrashedFolder(ctx, tx, userID, folderID)
	if err != nil {
		return folder{}, err
	}
	if found.ParentID == nil {
		return folder{}, errRootFolderOperation
	}
	parentPath, err := a.folderDiskPath(ctx, tx, userID, *found.ParentID)
	if err == sql.ErrNoRows {
		return folder{}, errOriginalLocationUnavailable
	}
	if err != nil {
		return folder{}, err
	}

	finalName, err := a.availableItemName(ctx, tx, userID, *found.ParentID, parentPath, found.Name)
	if err != nil {
		return folder{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)

	if _, err := tx.ExecContext(ctx, `
UPDATE folders
SET name = ?, deleted_at = NULL, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		finalName, now, folderID, userID); err != nil {
		return folder{}, err
	}
	if _, err := tx.ExecContext(ctx, `
WITH RECURSIVE subtree(id) AS (
	SELECT id
	FROM folders
	WHERE id = ? AND user_id = ?
	UNION ALL
	SELECT folders.id
	FROM folders
	JOIN subtree ON folders.parent_id = subtree.id
	WHERE folders.user_id = ? AND folders.deleted_at = ?
)
UPDATE folders
SET deleted_at = NULL, updated_at = ?
WHERE user_id = ? AND id IN (SELECT id FROM subtree) AND deleted_at = ?`,
		folderID, userID, userID, deletedAt, now, userID, deletedAt); err != nil {
		return folder{}, err
	}
	if _, err := tx.ExecContext(ctx, `
WITH RECURSIVE subtree(id) AS (
	SELECT id
	FROM folders
	WHERE id = ? AND user_id = ?
	UNION ALL
	SELECT folders.id
	FROM folders
	JOIN subtree ON folders.parent_id = subtree.id
	WHERE folders.user_id = ?
)
UPDATE files
SET deleted_at = NULL, updated_at = ?
WHERE user_id = ? AND folder_id IN (SELECT id FROM subtree) AND deleted_at = ?`,
		folderID, userID, userID, now, userID, deletedAt); err != nil {
		return folder{}, err
	}

	sourcePath := a.trashItemPath(userID, found.ID)
	targetPath := filepath.Join(parentPath, finalName)
	if err := os.Rename(sourcePath, targetPath); err != nil {
		return folder{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = os.Rename(targetPath, sourcePath)
		return folder{}, err
	}

	found.Name = finalName
	return found, nil
}

func (a *App) readTrashedFile(ctx context.Context, tx *sql.Tx, userID, fileID string) (fileRecord, error) {
	var file fileRecord
	err := tx.QueryRowContext(ctx, `
SELECT id, user_id, folder_id, name, size_bytes, content_type, created_at, updated_at
FROM files
WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		fileID, userID,
	).Scan(&file.ID, &file.UserID, &file.FolderID, &file.Name, &file.SizeBytes, &file.ContentType, &file.CreatedAt, &file.UpdatedAt)
	return file, err
}

func (a *App) readTrashedFolder(ctx context.Context, tx *sql.Tx, userID, folderID string) (folder, string, error) {
	var found folder
	var parentID sql.NullString
	var deletedAt string
	err := tx.QueryRowContext(ctx, `
SELECT id, user_id, parent_id, name, deleted_at
FROM folders
WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
		folderID, userID,
	).Scan(&found.ID, &found.UserID, &parentID, &found.Name, &deletedAt)
	if parentID.Valid {
		found.ParentID = &parentID.String
	}
	return found, deletedAt, err
}

func (a *App) topTrashItems(ctx context.Context, userID, olderThan string) ([]trashItem, error) {
	items := []trashItem{}
	ageClause := ""
	args := []any{userID}
	if olderThan != "" {
		ageClause = " AND files.deleted_at <= ?"
		args = append(args, olderThan)
	}
	fileRows, err := a.db.QueryContext(ctx, `
SELECT files.id
FROM files
JOIN folders ON folders.id = files.folder_id AND folders.user_id = files.user_id
WHERE files.user_id = ? AND files.deleted_at IS NOT NULL AND folders.deleted_at IS NULL`+ageClause,
		args...)
	if err != nil {
		return nil, err
	}
	defer fileRows.Close()
	for fileRows.Next() {
		var id string
		if err := fileRows.Scan(&id); err != nil {
			return nil, err
		}
		items = append(items, trashItem{kind: trashItemFile, id: id})
	}
	if err := fileRows.Err(); err != nil {
		return nil, err
	}

	ageClause = ""
	args = []any{userID}
	if olderThan != "" {
		ageClause = " AND folders.deleted_at <= ?"
		args = append(args, olderThan)
	}
	folderRows, err := a.db.QueryContext(ctx, `
SELECT folders.id
FROM folders
JOIN folders AS parent ON parent.id = folders.parent_id AND parent.user_id = folders.user_id
WHERE folders.user_id = ?
  AND folders.parent_id IS NOT NULL
  AND folders.deleted_at IS NOT NULL
  AND parent.deleted_at IS NULL`+ageClause,
		args...)
	if err != nil {
		return nil, err
	}
	defer folderRows.Close()
	for folderRows.Next() {
		var id string
		if err := folderRows.Scan(&id); err != nil {
			return nil, err
		}
		items = append(items, trashItem{kind: trashItemFolder, id: id})
	}
	return items, folderRows.Err()
}

func (a *App) permanentlyDeleteTrashItems(ctx context.Context, userID string, items []trashItem) error {
	if len(items) == 0 {
		return nil
	}

	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	removePaths := []string{}
	for _, item := range items {
		switch item.kind {
		case trashItemFile:
			result, err := tx.ExecContext(ctx, `
DELETE FROM files
WHERE id = ? AND user_id = ? AND deleted_at IS NOT NULL`,
				item.id, userID)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if affected == 1 {
				removePaths = append(removePaths, a.trashItemPath(userID, item.id))
			}
		case trashItemFolder:
			folderTrashPaths, err := a.deletedDescendantTrashPaths(ctx, tx, userID, item.id)
			if err != nil {
				return err
			}
			removePaths = append(removePaths, folderTrashPaths...)
			result, err := tx.ExecContext(ctx, `
DELETE FROM folders
WHERE id = ? AND user_id = ? AND parent_id IS NOT NULL AND deleted_at IS NOT NULL`,
				item.id, userID)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if affected == 1 {
				removePaths = append(removePaths, a.trashItemPath(userID, item.id))
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	for _, path := range removePaths {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) deletedDescendantTrashPaths(ctx context.Context, tx *sql.Tx, userID, folderID string) ([]string, error) {
	paths := []string{}

	fileRows, err := tx.QueryContext(ctx, `
WITH RECURSIVE subtree(id) AS (
	SELECT id
	FROM folders
	WHERE id = ? AND user_id = ?
	UNION ALL
	SELECT folders.id
	FROM folders
	JOIN subtree ON folders.parent_id = subtree.id
	WHERE folders.user_id = ?
)
SELECT id
FROM files
WHERE user_id = ? AND deleted_at IS NOT NULL AND folder_id IN (SELECT id FROM subtree)`,
		folderID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer fileRows.Close()
	for fileRows.Next() {
		var id string
		if err := fileRows.Scan(&id); err != nil {
			return nil, err
		}
		paths = append(paths, a.trashItemPath(userID, id))
	}
	if err := fileRows.Err(); err != nil {
		return nil, err
	}

	folderRows, err := tx.QueryContext(ctx, `
WITH RECURSIVE subtree(id) AS (
	SELECT id
	FROM folders
	WHERE id = ? AND user_id = ?
	UNION ALL
	SELECT folders.id
	FROM folders
	JOIN subtree ON folders.parent_id = subtree.id
	WHERE folders.user_id = ?
)
SELECT id
FROM folders
WHERE user_id = ? AND deleted_at IS NOT NULL AND id IN (SELECT id FROM subtree)`,
		folderID, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer folderRows.Close()
	for folderRows.Next() {
		var id string
		if err := folderRows.Scan(&id); err != nil {
			return nil, err
		}
		paths = append(paths, a.trashItemPath(userID, id))
	}
	return paths, folderRows.Err()
}

func (a *App) startTrashPurger(ctx context.Context) {
	if a.cfg.TrashPurgeInterval <= 0 {
		return
	}
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		ticker := time.NewTicker(a.cfg.TrashPurgeInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = a.purgeExpiredTrash(ctx)
			}
		}
	}()
}

func (a *App) purgeExpiredTrash(ctx context.Context) error {
	rows, err := a.db.QueryContext(ctx, "SELECT id FROM users")
	if err != nil {
		return err
	}
	defer rows.Close()

	userIDs := []string{}
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return err
		}
		userIDs = append(userIDs, userID)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	cutoff := time.Now().UTC().Add(-a.cfg.TrashRetention).Format(time.RFC3339Nano)
	for _, userID := range userIDs {
		items, err := a.topTrashItems(ctx, userID, cutoff)
		if err != nil {
			return err
		}
		if err := a.permanentlyDeleteTrashItems(ctx, userID, items); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) userTrashPath(userID string) string {
	return filepath.Join(a.cfg.DataDir, "trash", userID)
}

func (a *App) trashItemPath(userID, itemID string) string {
	return filepath.Join(a.userTrashPath(userID), itemID)
}
