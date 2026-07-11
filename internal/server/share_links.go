package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	shareTargetFile   = "file"
	shareTargetFolder = "folder"

	// Labels are a short human note ("For the design team"), not prose.
	shareLinkLabelMaxChars = 120
)

type shareLinkRecord struct {
	ID         string
	UserID     string
	TargetType string
	TargetID   string
	Token      string
	Label      string
	CreatedAt  string
}

type shareLinkResponse struct {
	ID         string `json:"id"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	URL        string `json:"url"`
	Label      string `json:"label"`
	CreatedAt  string `json:"created_at"`
}

type createShareLinkRequest struct {
	Label string `json:"label"`
}

// A Share Link as seen by its owner on the "Shared" overview: joined with the
// target so the UI can show what the link points at, and whether the target is
// currently available (a trashed target keeps the link but answers 410).
type ownedShareLinkResponse struct {
	ID              string `json:"id"`
	TargetType      string `json:"target_type"`
	TargetID        string `json:"target_id"`
	URL             string `json:"url"`
	Label           string `json:"label"`
	CreatedAt       string `json:"created_at"`
	TargetName      string `json:"target_name"`
	TargetAvailable bool   `json:"target_available"`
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
	// Set when the folder holds more files than one page: pass it back as
	// ?file_cursor= to fetch the following files. Only files are windowed.
	NextFileCursor string `json:"next_file_cursor,omitempty"`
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

	// The body is optional — an empty or absent body creates an unlabeled link.
	var createRequest createShareLinkRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&createRequest); err != nil && !errors.Is(err, io.EOF) {
		respondError(w, http.StatusBadRequest, "invalid json")
		return
	}
	label := strings.TrimSpace(createRequest.Label)
	if utf8.RuneCountInString(label) > shareLinkLabelMaxChars {
		respondError(w, http.StatusBadRequest, "label is too long")
		return
	}

	link, token, err := a.createShareLink(r.Context(), currentUser.ID, targetType, targetID, label)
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
		Label:      link.Label,
		CreatedAt:  link.CreatedAt,
	}})
}

func (a *App) handleListFileShareLinks(w http.ResponseWriter, r *http.Request) {
	a.handleListShareLinks(w, r, shareTargetFile, strings.TrimSpace(r.PathValue("id")))
}

func (a *App) handleListFolderShareLinks(w http.ResponseWriter, r *http.Request) {
	a.handleListShareLinks(w, r, shareTargetFolder, strings.TrimSpace(r.PathValue("id")))
}

func (a *App) handleListShareLinks(w http.ResponseWriter, r *http.Request, targetType, targetID string) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if targetID == "" {
		respondError(w, http.StatusNotFound, targetType+" not found")
		return
	}

	links, err := a.listShareLinks(r.Context(), currentUser.ID, targetType, targetID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, targetType+" not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list share links")
		return
	}

	response := make([]shareLinkResponse, 0, len(links))
	for _, link := range links {
		linkURL := ""
		if link.Token != "" {
			linkURL = a.shareLinkURL(r, link.Token)
		}
		response = append(response, shareLinkResponse{
			ID:         link.ID,
			TargetType: link.TargetType,
			TargetID:   link.TargetID,
			URL:        linkURL,
			Label:      link.Label,
			CreatedAt:  link.CreatedAt,
		})
	}
	respondJSON(w, http.StatusOK, map[string][]shareLinkResponse{"share_links": response})
}

func (a *App) handleListAllShareLinks(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	rows, err := a.db.QueryContext(r.Context(), `
SELECT sl.id, sl.target_type, sl.target_id, COALESCE(sl.token, ''), sl.label, sl.created_at,
	COALESCE(f.name, fo.name, ''),
	CASE
		WHEN sl.target_type = 'file' THEN f.id IS NOT NULL AND f.deleted_at IS NULL
		ELSE fo.id IS NOT NULL AND fo.deleted_at IS NULL
	END
FROM share_links sl
LEFT JOIN files f ON sl.target_type = 'file' AND f.id = sl.target_id AND f.user_id = sl.user_id
LEFT JOIN folders fo ON sl.target_type = 'folder' AND fo.id = sl.target_id AND fo.user_id = sl.user_id
WHERE sl.user_id = ? AND sl.revoked_at IS NULL
ORDER BY sl.created_at DESC, sl.id DESC`,
		currentUser.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list share links")
		return
	}
	defer rows.Close()

	links := make([]ownedShareLinkResponse, 0)
	for rows.Next() {
		var link ownedShareLinkResponse
		var token string
		if err := rows.Scan(&link.ID, &link.TargetType, &link.TargetID, &token, &link.Label, &link.CreatedAt,
			&link.TargetName, &link.TargetAvailable); err != nil {
			respondError(w, http.StatusInternalServerError, "list share links")
			return
		}
		if token != "" {
			link.URL = a.shareLinkURL(r, token)
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		respondError(w, http.StatusInternalServerError, "list share links")
		return
	}
	respondJSON(w, http.StatusOK, map[string][]ownedShareLinkResponse{"share_links": links})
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
		cursor, pageLimit, err := filePageParams(r)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid file cursor")
			return
		}
		response, err := a.readSharedFolderResponse(r.Context(), link, link.TargetID, cursor, pageLimit)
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
	cursor, pageLimit, err := filePageParams(r)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid file cursor")
		return
	}
	response, err := a.readSharedFolderResponse(r.Context(), link, folderID, cursor, pageLimit)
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
	file, path, ok := a.sharedScopedFileFromRequest(w, r)
	if !ok {
		return
	}
	// Shares the session endpoints' inline policy (see inlineSafeContentType):
	// the share page renders images/video/audio/PDF in place; script-capable
	// types (HTML, SVG, XML) are always attachments.
	a.serveFileDownload(w, r, file, path)
}

// handleGetSharedFilePreview serves the thumbnail for a file reachable through
// a Share Link — no session required, possession of the token is the grant.
// It authorizes with the exact same scoped lookup as the shared download
// handler (valid token, file inside the shared subtree, nothing trashed) and
// then only reads the already-generated preview asset: anonymous traffic can
// never trigger thumbnail generation, so a stranger with a link cannot make
// the server spawn ffmpeg/pdftoppm work. Missing previews are a plain 404,
// indistinguishable from an unknown file.
func (a *App) handleGetSharedFilePreview(w http.ResponseWriter, r *http.Request) {
	file, _, ok := a.sharedScopedFileFromRequest(w, r)
	if !ok {
		return
	}
	if a.previewer == nil {
		respondError(w, http.StatusNotFound, "preview not ready")
		return
	}
	asset, err := a.previewer.Preview(r.Context(), previewFileFromRecord(file))
	if errors.Is(err, ErrPreviewNotReady) {
		respondError(w, http.StatusNotFound, "preview not ready")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read preview")
		return
	}
	a.servePreviewAsset(w, r, asset)
}

// sharedScopedFileFromRequest resolves {token}/files/{id} to an authorized
// file record, writing the error response itself when it returns ok=false.
// Every token-scoped per-file endpoint (download, preview) must authorize
// through this single path so their access checks cannot drift apart.
// Status contract: 404 for unknown/revoked links, out-of-scope files, and
// missing files under a live folder link; 410 when the link is valid but its
// target subtree is in the owner's Trash.
func (a *App) sharedScopedFileFromRequest(w http.ResponseWriter, r *http.Request) (fileRecord, string, bool) {
	link, err := a.readShareLinkByToken(r.Context(), strings.TrimSpace(r.PathValue("token")))
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "share link not found")
		return fileRecord{}, "", false
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read share link")
		return fileRecord{}, "", false
	}

	fileID := strings.TrimSpace(r.PathValue("id"))
	if fileID == "" {
		respondError(w, http.StatusNotFound, "file not found")
		return fileRecord{}, "", false
	}
	if link.TargetType == shareTargetFile && fileID != link.TargetID {
		respondError(w, http.StatusNotFound, "file not found")
		return fileRecord{}, "", false
	}

	file, path, err := a.sharedScopedFileDownload(r.Context(), link, fileID)
	if err == sql.ErrNoRows {
		if link.TargetType == shareTargetFile {
			respondShareUnavailable(w)
			return fileRecord{}, "", false
		}
		available, availableErr := a.sharedFolderTargetAvailable(r.Context(), link.UserID, link.TargetID)
		if availableErr != nil {
			respondError(w, http.StatusInternalServerError, "read shared folder")
			return fileRecord{}, "", false
		}
		if !available {
			respondShareUnavailable(w)
			return fileRecord{}, "", false
		}
		respondError(w, http.StatusNotFound, "file not found")
		return fileRecord{}, "", false
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read shared file")
		return fileRecord{}, "", false
	}
	return file, path, true
}

func (a *App) createShareLink(ctx context.Context, userID, targetType, targetID, label string) (shareLinkRecord, string, error) {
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
		Label:      label,
		CreatedAt:  now,
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO share_links (id, user_id, target_type, target_id, token, token_hash, label, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		link.ID, link.UserID, link.TargetType, link.TargetID, token, hashSessionToken(token), link.Label, link.CreatedAt)
	if err != nil {
		return shareLinkRecord{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return shareLinkRecord{}, "", err
	}
	return link, token, nil
}

func (a *App) listShareLinks(ctx context.Context, userID, targetType, targetID string) ([]shareLinkRecord, error) {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	switch targetType {
	case shareTargetFile:
		if _, err := a.readOwnedFile(ctx, tx, userID, targetID); err != nil {
			return nil, err
		}
	case shareTargetFolder:
		if _, err := a.readOwnedFolder(ctx, tx, userID, targetID); err != nil {
			return nil, err
		}
	default:
		return nil, sql.ErrNoRows
	}

	rows, err := tx.QueryContext(ctx, `
SELECT id, user_id, target_type, target_id, COALESCE(token, ''), label, created_at
FROM share_links
WHERE user_id = ? AND target_type = ? AND target_id = ? AND revoked_at IS NULL
ORDER BY created_at DESC, id DESC`,
		userID, targetType, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []shareLinkRecord
	for rows.Next() {
		var link shareLinkRecord
		if err := rows.Scan(&link.ID, &link.UserID, &link.TargetType, &link.TargetID, &link.Token, &link.Label, &link.CreatedAt); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return links, tx.Commit()
}

// activeShareTargets returns the ids of every file and folder the user has at
// least one active (non-revoked) Share Link on. Listings use it to badge
// shared items; the row count is small (one per created link), so fetching
// all of them beats a dynamic IN clause per folder view.
func (a *App) activeShareTargets(ctx context.Context, userID string) (map[string]bool, map[string]bool, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT DISTINCT target_type, target_id
FROM share_links
WHERE user_id = ? AND revoked_at IS NULL`,
		userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	fileIDs := map[string]bool{}
	folderIDs := map[string]bool{}
	for rows.Next() {
		var targetType, targetID string
		if err := rows.Scan(&targetType, &targetID); err != nil {
			return nil, nil, err
		}
		switch targetType {
		case shareTargetFile:
			fileIDs[targetID] = true
		case shareTargetFolder:
			folderIDs[targetID] = true
		}
	}
	return fileIDs, folderIDs, rows.Err()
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

func (a *App) readSharedFolderResponse(ctx context.Context, link shareLinkRecord, folderID string, cursor *fileCursor, pageLimit int) (sharedFolderResponse, error) {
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
	// Cursor pages carry only the files window — the client already has the
	// folder envelope from the first page (see handleGetFolder).
	childFolders := []folder{}
	if cursor == nil {
		childFolders, err = a.childFoldersInTx(ctx, tx, link.UserID, folderID)
		if err != nil {
			return sharedFolderResponse{}, err
		}
	}
	childFiles, nextFileCursor, err := a.listFilesPage(ctx, tx, link.UserID, folderID, cursor, pageLimit)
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
		ShareLink:      link.summary(),
		Folder:         folderForShareResponse(found, link.TargetID),
		Folders:        foldersForShareResponse(childFolders, link.TargetID),
		Files:          files,
		NextFileCursor: nextFileCursor,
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
		CreatedAt:   file.CreatedAt,
		UpdatedAt:   file.UpdatedAt,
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
	base.Path = strings.TrimRight(base.Path, "/") + "/share/" + url.PathEscape(token)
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
