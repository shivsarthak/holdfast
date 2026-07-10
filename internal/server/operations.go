package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type renameItemRequest struct {
	Name string `json:"name"`
}

type itemSelectionRequest struct {
	FileIDs   []string `json:"file_ids"`
	FolderIDs []string `json:"folder_ids"`
	Files     []string `json:"files"`
	Folders   []string `json:"folders"`
}

type operationItemsResponse struct {
	Files   []fileRecord `json:"files"`
	Folders []folder     `json:"folders"`
}

func (a *App) handleRenameFile(w http.ResponseWriter, r *http.Request) {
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

	var renameRequest renameItemRequest
	if !decodeJSONRequest(w, r, &renameRequest) {
		return
	}
	name, ok := normalizeFileName(renameRequest.Name)
	if !ok {
		respondError(w, http.StatusBadRequest, "file name is invalid")
		return
	}

	renamed, err := a.renameFile(r.Context(), currentUser.ID, fileID, name)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}
	if err == errItemNameConflict {
		respondError(w, http.StatusConflict, "item name already exists")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "rename file")
		return
	}
	respondJSON(w, http.StatusOK, map[string]fileRecord{"file": renamed})
}

func (a *App) handleRenameFolder(w http.ResponseWriter, r *http.Request) {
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

	var renameRequest renameItemRequest
	if !decodeJSONRequest(w, r, &renameRequest) {
		return
	}
	name, ok := normalizeFolderName(renameRequest.Name)
	if !ok {
		respondError(w, http.StatusBadRequest, "folder name is invalid")
		return
	}

	renamed, err := a.renameFolder(r.Context(), currentUser.ID, folderID, name)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}
	if err == errRootFolderOperation {
		respondError(w, http.StatusBadRequest, "root folder cannot be renamed")
		return
	}
	if err == errItemNameConflict {
		respondError(w, http.StatusConflict, "item name already exists")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "rename folder")
		return
	}
	respondJSON(w, http.StatusOK, map[string]folder{"folder": renamed})
}

func (a *App) handleMoveItems(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	targetFolderID := strings.TrimSpace(r.PathValue("id"))
	if targetFolderID == "" {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}

	var moveRequest itemSelectionRequest
	if !decodeJSONRequest(w, r, &moveRequest) {
		return
	}
	fileIDs, folderIDs := moveRequest.itemIDs()
	if len(fileIDs) == 0 && len(folderIDs) == 0 {
		respondError(w, http.StatusBadRequest, "at least one item is required")
		return
	}

	moved, err := a.moveItems(r.Context(), currentUser.ID, targetFolderID, fileIDs, folderIDs)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "item not found")
		return
	}
	if err == errRootFolderOperation {
		respondError(w, http.StatusBadRequest, "root folder cannot be moved")
		return
	}
	if err == errInvalidFolderMove {
		respondError(w, http.StatusBadRequest, "folder cannot be moved into itself")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "move items")
		return
	}
	respondJSON(w, http.StatusOK, moved)
}

func (a *App) handleCopyItems(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	targetFolderID := strings.TrimSpace(r.PathValue("id"))
	if targetFolderID == "" {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}

	var copyRequest itemSelectionRequest
	if !decodeJSONRequest(w, r, &copyRequest) {
		return
	}
	fileIDs, folderIDs := copyRequest.itemIDs()
	if len(fileIDs) == 0 && len(folderIDs) == 0 {
		respondError(w, http.StatusBadRequest, "at least one item is required")
		return
	}

	copied, err := a.copyItems(r.Context(), currentUser.ID, targetFolderID, fileIDs, folderIDs)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "item not found")
		return
	}
	if err == errRootFolderOperation {
		respondError(w, http.StatusBadRequest, "root folder cannot be copied")
		return
	}
	if err == errInvalidFolderMove {
		respondError(w, http.StatusBadRequest, "folder cannot be copied into itself")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "copy items")
		return
	}
	respondJSON(w, http.StatusCreated, copied)
}

var (
	errItemNameConflict    = errors.New("item name conflict")
	errRootFolderOperation = errors.New("root folder operation")
	errInvalidFolderMove   = errors.New("invalid folder move")
)

func (req itemSelectionRequest) itemIDs() ([]string, []string) {
	fileIDs := normalizeIDs(append(req.FileIDs, req.Files...))
	folderIDs := normalizeIDs(append(req.FolderIDs, req.Folders...))
	return fileIDs, folderIDs
}

func normalizeIDs(ids []string) []string {
	normalized := make([]string, 0, len(ids))
	seen := map[string]struct{}{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		normalized = append(normalized, id)
	}
	return normalized
}

func decodeJSONRequest(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		respondError(w, http.StatusBadRequest, "invalid json")
		return false
	}
	return true
}

func (a *App) renameFile(ctx context.Context, userID, fileID, name string) (fileRecord, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fileRecord{}, err
	}
	defer tx.Rollback()

	file, err := a.readOwnedFile(ctx, tx, userID, fileID)
	if err != nil {
		return fileRecord{}, err
	}
	if file.Name == name {
		return file, tx.Commit()
	}

	folderPath, err := a.folderDiskPath(ctx, tx, userID, file.FolderID)
	if err != nil {
		return fileRecord{}, err
	}
	available, err := a.itemNameAvailable(ctx, tx, userID, file.FolderID, folderPath, name)
	if err != nil {
		return fileRecord{}, err
	}
	if !available {
		return fileRecord{}, errItemNameConflict
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `
UPDATE files
SET name = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		name, now, fileID, userID); err != nil {
		return fileRecord{}, err
	}

	oldPath := filepath.Join(folderPath, file.Name)
	newPath := filepath.Join(folderPath, name)
	if err := os.Rename(oldPath, newPath); err != nil {
		return fileRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = os.Rename(newPath, oldPath)
		return fileRecord{}, err
	}

	file.Name = name
	return file, nil
}

func (a *App) renameFolder(ctx context.Context, userID, folderID, name string) (folder, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return folder{}, err
	}
	defer tx.Rollback()

	found, err := a.readOwnedFolder(ctx, tx, userID, folderID)
	if err != nil {
		return folder{}, err
	}
	if found.ParentID == nil {
		return folder{}, errRootFolderOperation
	}
	if found.Name == name {
		return found, tx.Commit()
	}

	parentPath, err := a.folderDiskPath(ctx, tx, userID, *found.ParentID)
	if err != nil {
		return folder{}, err
	}
	available, err := a.itemNameAvailable(ctx, tx, userID, *found.ParentID, parentPath, name)
	if err != nil {
		return folder{}, err
	}
	if !available {
		return folder{}, errItemNameConflict
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, `
UPDATE folders
SET name = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND parent_id IS NOT NULL`,
		name, now, folderID, userID); err != nil {
		return folder{}, err
	}

	oldPath := filepath.Join(parentPath, found.Name)
	newPath := filepath.Join(parentPath, name)
	if err := os.Rename(oldPath, newPath); err != nil {
		return folder{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = os.Rename(newPath, oldPath)
		return folder{}, err
	}

	found.Name = name
	return found, nil
}

func (a *App) moveItems(ctx context.Context, userID, targetFolderID string, fileIDs, folderIDs []string) (operationItemsResponse, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return operationItemsResponse{}, err
	}
	defer tx.Rollback()

	targetPath, err := a.folderDiskPath(ctx, tx, userID, targetFolderID)
	if err != nil {
		return operationItemsResponse{}, err
	}

	undos := []func(){}
	committed := false
	defer func() {
		if !committed {
			runUndos(undos)
		}
	}()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	response := operationItemsResponse{
		Files:   []fileRecord{},
		Folders: []folder{},
	}

	for _, fileID := range fileIDs {
		file, err := a.readOwnedFile(ctx, tx, userID, fileID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		if file.FolderID == targetFolderID {
			response.Files = append(response.Files, file)
			continue
		}

		sourceFolderPath, err := a.folderDiskPath(ctx, tx, userID, file.FolderID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		finalName, err := a.availableFileName(ctx, tx, userID, targetFolderID, targetPath, file.Name)
		if err != nil {
			return operationItemsResponse{}, err
		}

		if _, err := tx.ExecContext(ctx, `
UPDATE files
SET folder_id = ?, name = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
			targetFolderID, finalName, now, file.ID, userID); err != nil {
			return operationItemsResponse{}, err
		}

		sourcePath := filepath.Join(sourceFolderPath, file.Name)
		targetItemPath := filepath.Join(targetPath, finalName)
		if err := os.Rename(sourcePath, targetItemPath); err != nil {
			return operationItemsResponse{}, err
		}
		undos = append(undos, func() {
			_ = os.Rename(targetItemPath, sourcePath)
		})

		file.FolderID = targetFolderID
		file.Name = finalName
		response.Files = append(response.Files, file)
	}

	for _, folderID := range folderIDs {
		movedFolder, err := a.readOwnedFolder(ctx, tx, userID, folderID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		if movedFolder.ParentID == nil {
			return operationItemsResponse{}, errRootFolderOperation
		}
		if wouldMoveFolderIntoItself(ctx, tx, userID, folderID, targetFolderID) {
			return operationItemsResponse{}, errInvalidFolderMove
		}
		if *movedFolder.ParentID == targetFolderID {
			response.Folders = append(response.Folders, movedFolder)
			continue
		}

		sourceParentPath, err := a.folderDiskPath(ctx, tx, userID, *movedFolder.ParentID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		finalName, err := a.availableItemName(ctx, tx, userID, targetFolderID, targetPath, movedFolder.Name)
		if err != nil {
			return operationItemsResponse{}, err
		}

		if _, err := tx.ExecContext(ctx, `
UPDATE folders
SET parent_id = ?, name = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND parent_id IS NOT NULL`,
			targetFolderID, finalName, now, movedFolder.ID, userID); err != nil {
			return operationItemsResponse{}, err
		}

		sourcePath := filepath.Join(sourceParentPath, movedFolder.Name)
		targetItemPath := filepath.Join(targetPath, finalName)
		if err := os.Rename(sourcePath, targetItemPath); err != nil {
			return operationItemsResponse{}, err
		}
		undos = append(undos, func() {
			_ = os.Rename(targetItemPath, sourcePath)
		})

		movedFolder.ParentID = &targetFolderID
		movedFolder.Name = finalName
		response.Folders = append(response.Folders, movedFolder)
	}

	if err := tx.Commit(); err != nil {
		return operationItemsResponse{}, err
	}
	committed = true
	return response, nil
}

func (a *App) copyItems(ctx context.Context, userID, targetFolderID string, fileIDs, folderIDs []string) (operationItemsResponse, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return operationItemsResponse{}, err
	}
	defer tx.Rollback()

	targetPath, err := a.folderDiskPath(ctx, tx, userID, targetFolderID)
	if err != nil {
		return operationItemsResponse{}, err
	}

	cleanupPaths := []string{}
	committed := false
	defer func() {
		if !committed {
			for i := len(cleanupPaths) - 1; i >= 0; i-- {
				_ = os.RemoveAll(cleanupPaths[i])
			}
		}
	}()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	response := operationItemsResponse{
		Files:   []fileRecord{},
		Folders: []folder{},
	}

	for _, fileID := range fileIDs {
		source, err := a.readOwnedFile(ctx, tx, userID, fileID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		sourceFolderPath, err := a.folderDiskPath(ctx, tx, userID, source.FolderID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		finalName, err := a.availableFileName(ctx, tx, userID, targetFolderID, targetPath, source.Name)
		if err != nil {
			return operationItemsResponse{}, err
		}

		copied := fileRecord{
			ID:          randomID(),
			UserID:      userID,
			FolderID:    targetFolderID,
			Name:        finalName,
			SizeBytes:   source.SizeBytes,
			ContentType: source.ContentType,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			copied.ID, copied.UserID, copied.FolderID, copied.Name, copied.SizeBytes, copied.ContentType, now, now); err != nil {
			return operationItemsResponse{}, err
		}

		targetItemPath := filepath.Join(targetPath, finalName)
		if err := copyFileExclusive(filepath.Join(sourceFolderPath, source.Name), targetItemPath); err != nil {
			return operationItemsResponse{}, err
		}
		cleanupPaths = append(cleanupPaths, targetItemPath)
		response.Files = append(response.Files, copied)
	}

	for _, folderID := range folderIDs {
		source, err := a.readOwnedFolder(ctx, tx, userID, folderID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		if source.ParentID == nil {
			return operationItemsResponse{}, errRootFolderOperation
		}
		if wouldMoveFolderIntoItself(ctx, tx, userID, folderID, targetFolderID) {
			return operationItemsResponse{}, errInvalidFolderMove
		}
		sourcePath, err := a.folderDiskPath(ctx, tx, userID, source.ID)
		if err != nil {
			return operationItemsResponse{}, err
		}
		finalName, err := a.availableItemName(ctx, tx, userID, targetFolderID, targetPath, source.Name)
		if err != nil {
			return operationItemsResponse{}, err
		}

		cleanupPaths = append(cleanupPaths, filepath.Join(targetPath, finalName))
		copiedFolder, err := a.copyFolderTree(ctx, tx, userID, source.ID, targetFolderID, sourcePath, targetPath, finalName, now)
		if err != nil {
			return operationItemsResponse{}, err
		}
		response.Folders = append(response.Folders, copiedFolder)
	}

	if err := tx.Commit(); err != nil {
		return operationItemsResponse{}, err
	}
	committed = true
	return response, nil
}

func (a *App) copyFolderTree(ctx context.Context, tx *sql.Tx, userID, sourceFolderID, targetParentID, sourcePath, targetParentPath, finalName, timestamp string) (folder, error) {
	copied := folder{
		ID:       randomID(),
		UserID:   userID,
		ParentID: &targetParentID,
		Name:     finalName,
	}
	if _, err := tx.ExecContext(ctx, `
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`,
		copied.ID, copied.UserID, targetParentID, copied.Name, timestamp, timestamp); err != nil {
		return folder{}, err
	}

	targetPath := filepath.Join(targetParentPath, finalName)
	if err := os.Mkdir(targetPath, 0o750); err != nil {
		return folder{}, err
	}

	files, err := a.filesInFolder(ctx, tx, userID, sourceFolderID)
	if err != nil {
		return folder{}, err
	}
	for _, sourceFile := range files {
		newFile := fileRecord{
			ID:          randomID(),
			UserID:      userID,
			FolderID:    copied.ID,
			Name:        sourceFile.Name,
			SizeBytes:   sourceFile.SizeBytes,
			ContentType: sourceFile.ContentType,
			CreatedAt:   timestamp,
			UpdatedAt:   timestamp,
		}
		if _, err := tx.ExecContext(ctx, `
INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			newFile.ID, newFile.UserID, newFile.FolderID, newFile.Name, newFile.SizeBytes, newFile.ContentType, timestamp, timestamp); err != nil {
			return folder{}, err
		}
		if err := copyFileExclusive(filepath.Join(sourcePath, sourceFile.Name), filepath.Join(targetPath, sourceFile.Name)); err != nil {
			return folder{}, err
		}
	}

	childFolders, err := a.childFoldersInTx(ctx, tx, userID, sourceFolderID)
	if err != nil {
		return folder{}, err
	}
	for _, sourceChild := range childFolders {
		sourceChildPath := filepath.Join(sourcePath, sourceChild.Name)
		if _, err := a.copyFolderTree(ctx, tx, userID, sourceChild.ID, copied.ID, sourceChildPath, targetPath, sourceChild.Name, timestamp); err != nil {
			return folder{}, err
		}
	}
	return copied, nil
}

func (a *App) filesInFolder(ctx context.Context, tx *sql.Tx, userID, folderID string) ([]fileRecord, error) {
	rows, err := tx.QueryContext(ctx, `
SELECT id, user_id, folder_id, name, size_bytes, content_type, created_at, updated_at
FROM files
WHERE user_id = ? AND folder_id = ? AND deleted_at IS NULL
ORDER BY lower(name), name`,
		userID, folderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := []fileRecord{}
	for rows.Next() {
		var file fileRecord
		if err := rows.Scan(&file.ID, &file.UserID, &file.FolderID, &file.Name, &file.SizeBytes, &file.ContentType, &file.CreatedAt, &file.UpdatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, rows.Err()
}

func (a *App) childFoldersInTx(ctx context.Context, tx *sql.Tx, userID, parentID string) ([]folder, error) {
	rows, err := tx.QueryContext(ctx, `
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
		var parent sql.NullString
		if err := rows.Scan(&child.ID, &child.UserID, &parent, &child.Name); err != nil {
			return nil, err
		}
		if parent.Valid {
			child.ParentID = &parent.String
		}
		folders = append(folders, child)
	}
	return folders, rows.Err()
}

func (a *App) availableItemName(ctx context.Context, tx *sql.Tx, userID, folderID, folderPath, requestedName string) (string, error) {
	base, ext := splitFileName(requestedName)
	for i := 0; ; i++ {
		candidate := requestedName
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		available, err := a.itemNameAvailable(ctx, tx, userID, folderID, folderPath, candidate)
		if err != nil {
			return "", err
		}
		if available {
			return candidate, nil
		}
	}
}

func (a *App) itemNameAvailable(ctx context.Context, tx *sql.Tx, userID, folderID, folderPath, name string) (bool, error) {
	var existing int
	err := tx.QueryRowContext(ctx, `
SELECT COUNT(*)
FROM (
	SELECT name FROM files WHERE user_id = ? AND folder_id = ? AND name = ? AND deleted_at IS NULL
	UNION ALL
	SELECT name FROM folders WHERE user_id = ? AND parent_id = ? AND name = ? AND deleted_at IS NULL
)`,
		userID, folderID, name,
		userID, folderID, name,
	).Scan(&existing)
	if err != nil {
		return false, err
	}
	if existing != 0 {
		return false, nil
	}
	if _, err := os.Stat(filepath.Join(folderPath, name)); err == nil {
		return false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	return true, nil
}

func wouldMoveFolderIntoItself(ctx context.Context, tx *sql.Tx, userID, movingFolderID, targetFolderID string) bool {
	var found int
	err := tx.QueryRowContext(ctx, `
WITH RECURSIVE ancestors(id, parent_id) AS (
	SELECT id, parent_id
	FROM folders
	WHERE id = ? AND user_id = ? AND deleted_at IS NULL
	UNION ALL
	SELECT folders.id, folders.parent_id
	FROM folders
	JOIN ancestors ON folders.id = ancestors.parent_id
	WHERE folders.user_id = ? AND folders.deleted_at IS NULL
)
SELECT 1
FROM ancestors
WHERE id = ?
LIMIT 1`,
		targetFolderID, userID, userID, movingFolderID).Scan(&found)
	return err == nil
}

func runUndos(undos []func()) {
	for i := len(undos) - 1; i >= 0; i-- {
		undos[i]()
	}
}

func copyFileExclusive(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	target, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return err
	}
	copied := false
	defer func() {
		if !copied {
			_ = os.Remove(dst)
		}
	}()

	if _, err := io.Copy(target, source); err != nil {
		_ = target.Close()
		return err
	}
	if err := target.Sync(); err != nil {
		_ = target.Close()
		return err
	}
	if err := target.Close(); err != nil {
		return err
	}
	copied = true
	return nil
}
