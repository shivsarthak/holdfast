package server

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

const (
	shareTargetFile   = "file"
	shareTargetFolder = "folder"
)

type shareLinkRecord struct {
	ID         string
	UserID     string
	TargetType string
	TargetID   string
	CreatedAt  string
}

type shareLinkResponse struct {
	ID         string `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	URL        string `json:"url"`
	CreatedAt  string `json:"created_at"`
}

type sharedFolder struct {
	ID       string  `json:"id"`
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
}

type sharedLinkSummary struct {
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
}

type sharedFileResponse struct {
	ShareLink   sharedLinkSummary `json:"share_link"`
	File        listedFile        `json:"file"`
	DownloadURL string            `json:"download_url"`
}

type sharedFolderResponse struct {
	ShareLink sharedLinkSummary `json:"share_link"`
	Folder    sharedFolder      `json:"folder"`
	Folders   []sharedFolder    `json:"folders"`
	Files     []listedFile      `json:"files"`
}

func (a *App) handleCreateFileShareLink(w http.ResponseWriter, r *http.Request) {
	a.handleCreateShareLink(w, r, shareTargetFile, strings.TrimSpace(r.PathValue("id")))
}

func (a *App) handleCreateFolderShareLink(w http.ResponseWriter, r *http.Request) {
	a.handleCreateShareLink(w, r, shareTargetFolder, strings.TrimSpace(r.PathValue("id")))
}

func (a *App) handleCreateShareLink(w http.ResponseWriter, r *http.Request, targetType, targetID string) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if targetID == "" {
		respondError(w, http.StatusNotFound, targetType+" not found")
		return
	}

	link, token, err := a.createShareLink(r.Context(), currentUser.ID, targetType, targetID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, targetType+" not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "create share link")
		return
	}

	respondJSON(w, http.StatusCreated, map[string]shareLinkResponse{"share_link": {
		ID:         link.ID,
		TargetType: link.TargetType,
		TargetID:   link.TargetID,
		URL:        a.shareLinkURL(r, token),
		CreatedAt:  link.CreatedAt,
	}})
}

func (a *App) handleRevokeShareLink(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	linkID := strings.TrimSpace(r.PathValue("id"))
	if linkID == "" {
		respondError(w, http.StatusNotFound, "share link not found")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := a.db.ExecContext(r.Context(), `
UPDATE share_links
SET revoked_at = ?
WHERE id = ? AND user_id = ? AND revoked_at IS NULL`,
		now, linkID, currentUser.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "revoke share link")
		return
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "revoke share link")
		return
	}
	if rowsAffected != 1 {
		respondError(w, http.StatusNotFound, "share link not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleResolveShareLink(w http.ResponseWriter, r *http.Request) {
	link, err := a.readShareLinkByToken(r.Context(), strings.TrimSpace(r.PathValue("token")))
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "share link not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read share link")
		return
	}

	switch link.TargetType {
	case shareTargetFile:
		file, err := a.readSharedFileTarget(r.Context(), link.UserID, link.TargetID)
		if err == sql.ErrNoRows {
			respondShareUnavailable(w)
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "read shared file")
			return
		}
		respondJSON(w, http.StatusOK, sharedFileResponse{
			ShareLink:   link.summary(),
			File:        listedFileFromRecord(file),
			DownloadURL: a.sharedFileDownloadURL(r, link.TargetID),
		})
	case shareTargetFolder:
		response, err := a.readSharedFolderResponse(r.Context(), link, link.TargetID)
		if err == sql.ErrNoRows {
			respondShareUnavailable(w)
			return
		}
		if err != nil {
			respondError(w, http.StatusInternalServerError, "read shared folder")
			return
		}
		respondJSON(w, http.StatusOK, response)
	default:
		respondShareUnavailable(w)
	}
}

func (a *App) handleListSharedFolder(w http.ResponseWriter, r *http.Request) {
	link, err := a.readShareLinkByToken(r.Context(), strings.TrimSpace(r.PathValue("token")))
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "share link not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read share link")
		return
	}
	if link.TargetType != shareTargetFolder {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}

	folderID := strings.TrimSpace(r.PathValue("id"))
	if folderID == "" {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}
	response, err := a.readSharedFolderResponse(r.Context(), link, folderID)
	if err == sql.ErrNoRows {
		available, availableErr := a.sharedFolderTargetAvailable(r.Context(), link.UserID, link.TargetID)
		if availableErr != nil {
			respondError(w, http.StatusInternalServerError, "read shared folder")
			return
		}
		if !available {
			respondShareUnavailable(w)
			return
		}
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read shared folder")
		return
	}
	respondJSON(w, http.StatusOK, response)
}

func (a *App) handleDownloadSharedLinkFile(w http.ResponseWriter, r *http.Request) {
	link, err := a.readShareLinkByToken(r.Context(), strings.TrimSpace(r.PathValue("token")))
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "share link not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read share link")
		return
	}
	if link.TargetType != shareTargetFile {
		respondError(w, http.StatusBadRequest, "share link is not a file")
		return
	}

	file, path, err := a.sharedFileDownload(r.Context(), link.UserID, link.TargetID)
	if err == sql.ErrNoRows {
		respondShareUnavailable(w)
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read shared file")
		return
	}
	a.serveFileDownload(w, r, file, path)
}

func (a *App) handleDownloadSharedFile(w http.ResponseWriter, r *http.Request) {
	link, err := a.readShareLinkByToken(r.Context(), strings.TrimSpace(r.PathValue("token")))
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "share link not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read share link")
		return
	}

	fileID := strings.TrimSpace(r.PathValue("id"))
	if fileID == "" {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}
	if link.TargetType == shareTargetFile && fileID != link.TargetID {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}

	file, path, err := a.sharedScopedFileDownload(r.Context(), link, fileID)
	if err == sql.ErrNoRows {
		if link.TargetType == shareTargetFile {
			respondShareUnavailable(w)
			return
		}
		available, availableErr := a.sharedFolderTargetAvailable(r.Context(), link.UserID, link.TargetID)
		if availableErr != nil {
			respondError(w, http.StatusInternalServerError, "read shared folder")
			return
		}
		if !available {
			respondShareUnavailable(w)
			return
		}
		respondError(w, http.StatusNotFound, "file not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read shared file")
		return
	}
	a.serveFileDownload(w, r, file, path)
}

func (a *App) createShareLink(ctx context.Context, userID, targetType, targetID string) (shareLinkRecord, string, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return shareLinkRecord{}, "", err
	}
	defer tx.Rollback()

	switch targetType {
	case shareTargetFile:
		if _, err := a.readOwnedFile(ctx, tx, userID, targetID); err != nil {
			return shareLinkRecord{}, "", err
		}
	case shareTargetFolder:
		if _, err := a.readOwnedFolder(ctx, tx, userID, targetID); err != nil {
			return shareLinkRecord{}, "", err
		}
	default:
		return shareLinkRecord{}, "", sql.ErrNoRows
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	token := randomSessionToken()
	link := shareLinkRecord{
		ID:         randomID(),
		UserID:     userID,
		TargetType: targetType,
		TargetID:   targetID,
		CreatedAt:  now,
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO share_links (id, user_id, target_type, target_id, token_hash, created_at)
VALUES (?, ?, ?, ?, ?, ?)`,
		link.ID, link.UserID, link.TargetType, link.TargetID, hashSessionToken(token), link.CreatedAt)
	if err != nil {
		return shareLinkRecord{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return shareLinkRecord{}, "", err
	}
	return link, token, nil
}

func (a *App) readShareLinkByToken(ctx context.Context, token string) (shareLinkRecord, error) {
	if token == "" {
		return shareLinkRecord{}, sql.ErrNoRows
	}
	var link shareLinkRecord
	err := a.db.QueryRowContext(ctx, `
SELECT id, user_id, target_type, target_id, created_at
FROM share_links
WHERE token_hash = ? AND revoked_at IS NULL`,
		hashSessionToken(token),
	).Scan(&link.ID, &link.UserID, &link.TargetType, &link.TargetID, &link.CreatedAt)
	return link, err
}

func (a *App) readSharedFileTarget(ctx context.Context, userID, fileID string) (fileRecord, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fileRecord{}, err
	}
	defer tx.Rollback()

	file, err := a.readOwnedFile(ctx, tx, userID, fileID)
	if err != nil {
		return fileRecord{}, err
	}
	if _, err := a.folderDiskPath(ctx, tx, userID, file.FolderID); err != nil {
		return fileRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return fileRecord{}, err
	}
	return file, nil
}

func (a *App) readSharedFolderResponse(ctx context.Context, link shareLinkRecord, folderID string) (sharedFolderResponse, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return sharedFolderResponse{}, err
	}
	defer tx.Rollback()

	if _, err := a.readOwnedFolder(ctx, tx, link.UserID, link.TargetID); err != nil {
		return sharedFolderResponse{}, err
	}
	if !a.folderWithinSharedFolder(ctx, tx, link.UserID, link.TargetID, folderID) {
		return sharedFolderResponse{}, sql.ErrNoRows
	}
	found, err := a.readOwnedFolder(ctx, tx, link.UserID, folderID)
	if err != nil {
		return sharedFolderResponse{}, err
	}
	childFolders, err := a.childFoldersInTx(ctx, tx, link.UserID, folderID)
	if err != nil {
		return sharedFolderResponse{}, err
	}
	childFiles, err := a.filesInFolder(ctx, tx, link.UserID, folderID)
	if err != nil {
		return sharedFolderResponse{}, err
	}
	if err := tx.Commit(); err != nil {
		return sharedFolderResponse{}, err
	}

	files := make([]listedFile, 0, len(childFiles))
	for _, file := range childFiles {
		files = append(files, listedFileFromRecord(file))
	}
	return sharedFolderResponse{
		ShareLink: link.summary(),
		Folder:    folderForShareResponse(found, link.TargetID),
		Folders:   foldersForShareResponse(childFolders, link.TargetID),
		Files:     files,
	}, nil
}

func (a *App) sharedFolderTargetAvailable(ctx context.Context, userID, folderID string) (bool, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if _, err := a.readOwnedFolder(ctx, tx, userID, folderID); err == sql.ErrNoRows {
		return false, tx.Commit()
	} else if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func (a *App) sharedScopedFileDownload(ctx context.Context, link shareLinkRecord, fileID string) (fileRecord, string, error) {
	switch link.TargetType {
	case shareTargetFile:
		return a.sharedFileDownload(ctx, link.UserID, link.TargetID)
	case shareTargetFolder:
		return a.sharedFolderFileDownload(ctx, link.UserID, link.TargetID, fileID)
	default:
		return fileRecord{}, "", sql.ErrNoRows
	}
}

func (a *App) sharedFileDownload(ctx context.Context, userID, fileID string) (fileRecord, string, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fileRecord{}, "", err
	}
	defer tx.Rollback()

	file, err := a.readOwnedFile(ctx, tx, userID, fileID)
	if err != nil {
		return fileRecord{}, "", err
	}
	folderPath, err := a.folderDiskPath(ctx, tx, userID, file.FolderID)
	if err != nil {
		return fileRecord{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return fileRecord{}, "", err
	}
	return file, filepath.Join(folderPath, file.Name), nil
}

func (a *App) sharedFolderFileDownload(ctx context.Context, userID, rootFolderID, fileID string) (fileRecord, string, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return fileRecord{}, "", err
	}
	defer tx.Rollback()

	if _, err := a.readOwnedFolder(ctx, tx, userID, rootFolderID); err != nil {
		return fileRecord{}, "", err
	}
	file, err := a.readOwnedFile(ctx, tx, userID, fileID)
	if err != nil {
		return fileRecord{}, "", err
	}
	if !a.folderWithinSharedFolder(ctx, tx, userID, rootFolderID, file.FolderID) {
		return fileRecord{}, "", sql.ErrNoRows
	}
	folderPath, err := a.folderDiskPath(ctx, tx, userID, file.FolderID)
	if err != nil {
		return fileRecord{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return fileRecord{}, "", err
	}
	return file, filepath.Join(folderPath, file.Name), nil
}

func (a *App) folderWithinSharedFolder(ctx context.Context, tx *sql.Tx, userID, rootFolderID, folderID string) bool {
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
		folderID, userID, userID, rootFolderID).Scan(&found)
	return err == nil
}

func (link shareLinkRecord) summary() sharedLinkSummary {
	return sharedLinkSummary{
		TargetType: link.TargetType,
		TargetID:   link.TargetID,
	}
}

func listedFileFromRecord(file fileRecord) listedFile {
	return listedFile{
		ID:          file.ID,
		FolderID:    file.FolderID,
		Name:        file.Name,
		SizeBytes:   file.SizeBytes,
		ContentType: file.ContentType,
	}
}

func folderForShareResponse(found folder, rootFolderID string) sharedFolder {
	var parentID *string
	if found.ID != rootFolderID {
		parentID = found.ParentID
	}
	return sharedFolder{
		ID:       found.ID,
		ParentID: parentID,
		Name:     found.Name,
	}
}

func foldersForShareResponse(folders []folder, rootFolderID string) []sharedFolder {
	response := make([]sharedFolder, 0, len(folders))
	for _, found := range folders {
		response = append(response, folderForShareResponse(found, rootFolderID))
	}
	return response
}

func (a *App) shareLinkURL(r *http.Request, token string) string {
	base := a.ExternalBaseURL(r)
	base.Path = strings.TrimRight(base.Path, "/") + "/api/share-links/" + url.PathEscape(token)
	base.RawQuery = ""
	base.Fragment = ""
	return base.String()
}

func (a *App) sharedFileDownloadURL(r *http.Request, fileID string) string {
	base := a.ExternalBaseURL(r)
	base.Path = strings.TrimRight(base.Path, "/") + strings.TrimRight(r.URL.Path, "/") + "/files/" + url.PathEscape(fileID) + "/download"
	base.RawQuery = ""
	base.Fragment = ""
	return base.String()
}

func respondShareUnavailable(w http.ResponseWriter) {
	respondError(w, http.StatusGone, "share link unavailable")
}
