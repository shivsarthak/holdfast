package server

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const tusVersion = "1.0.0"

type fileRecord struct {
	ID          string `json:"id"`
	UserID      string `json:"user_id"`
	FolderID    string `json:"folder_id"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type uploadSession struct {
	ID              string
	UserID          string
	FolderID        string
	OriginalName    string
	ContentType     string
	LengthBytes     int64
	OffsetBytes     int64
	CompletedFileID sql.NullString
}

type completedUpload struct {
	file     fileRecord
	diskPath string
}

func (a *App) handleCreateUpload(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !requireTusVersion(w, r) {
		return
	}

	folderID := strings.TrimSpace(r.PathValue("id"))
	if folderID == "" {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	}

	uploadLength, ok := parseUploadLength(w, r)
	if !ok {
		return
	}
	metadata, ok := parseUploadMetadata(w, r)
	if !ok {
		return
	}
	fileName, ok := normalizeFileName(metadata["filename"])
	if !ok {
		respondError(w, http.StatusBadRequest, "file name is invalid")
		return
	}
	relativeSegments, ok := splitRelativeFolderPath(metadata["relativePath"])
	if !ok {
		respondError(w, http.StatusBadRequest, "relative path is invalid")
		return
	}
	contentType := strings.TrimSpace(metadata["filetype"])
	if contentType == "" {
		contentType = strings.TrimSpace(metadata["contentType"])
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	uploadID := randomID()

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "begin upload")
		return
	}
	defer tx.Rollback()

	if _, err := a.readOwnedFolder(r.Context(), tx, currentUser.ID, folderID); err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "folder not found")
		return
	} else if err != nil {
		respondError(w, http.StatusInternalServerError, "read folder")
		return
	}

	targetFolderID := folderID
	if len(relativeSegments) > 0 {
		targetFolderID, err = a.resolveOrCreateFolderPath(r.Context(), tx, currentUser.ID, folderID, relativeSegments)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "create folder path")
			return
		}
	}

	if err := os.MkdirAll(a.userUploadTempDir(currentUser.ID), 0o750); err != nil {
		respondError(w, http.StatusInternalServerError, "create upload directory")
		return
	}
	tempFile, err := os.OpenFile(a.uploadTempPath(currentUser.ID, uploadID), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "create upload")
		return
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(a.uploadTempPath(currentUser.ID, uploadID))
		respondError(w, http.StatusInternalServerError, "create upload")
		return
	}

	_, err = tx.ExecContext(r.Context(), `
INSERT INTO upload_sessions (id, user_id, folder_id, original_name, content_type, length_bytes, offset_bytes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		uploadID, currentUser.ID, targetFolderID, fileName, contentType, uploadLength, now, now)
	if err != nil {
		_ = os.Remove(a.uploadTempPath(currentUser.ID, uploadID))
		respondError(w, http.StatusInternalServerError, "record upload")
		return
	}
	if err := tx.Commit(); err != nil {
		_ = os.Remove(a.uploadTempPath(currentUser.ID, uploadID))
		respondError(w, http.StatusInternalServerError, "finish create upload")
		return
	}

	setTusHeaders(w)
	w.Header().Set("Location", a.uploadLocation(r, uploadID))
	w.Header().Set("Upload-Offset", "0")
	w.WriteHeader(http.StatusCreated)
}

func (a *App) handleHeadUpload(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !requireTusVersion(w, r) {
		return
	}

	upload, err := a.readUploadSession(r, currentUser.ID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "upload not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read upload")
		return
	}

	setTusHeaders(w)
	w.Header().Set("Upload-Offset", strconv.FormatInt(upload.OffsetBytes, 10))
	w.Header().Set("Upload-Length", strconv.FormatInt(upload.LengthBytes, 10))
	w.WriteHeader(http.StatusOK)
}

func (a *App) handlePatchUpload(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	if !requireTusVersion(w, r) {
		return
	}
	if contentType := r.Header.Get("Content-Type"); contentType != "" && contentType != "application/offset+octet-stream" {
		respondError(w, http.StatusUnsupportedMediaType, "content type must be application/offset+octet-stream")
		return
	}

	upload, err := a.readUploadSession(r, currentUser.ID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "upload not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read upload")
		return
	}
	if upload.CompletedFileID.Valid {
		setTusHeaders(w)
		w.Header().Set("Upload-Offset", strconv.FormatInt(upload.OffsetBytes, 10))
		respondError(w, http.StatusConflict, "upload already completed")
		return
	}

	requestOffset, ok := parseUploadOffset(w, r)
	if !ok {
		return
	}
	if requestOffset != upload.OffsetBytes {
		setTusHeaders(w)
		w.Header().Set("Upload-Offset", strconv.FormatInt(upload.OffsetBytes, 10))
		respondError(w, http.StatusConflict, "upload offset mismatch")
		return
	}

	remaining := upload.LengthBytes - upload.OffsetBytes
	if r.ContentLength > remaining {
		respondError(w, http.StatusRequestEntityTooLarge, "upload exceeds declared length")
		return
	}

	tempPath := a.uploadTempPath(currentUser.ID, upload.ID)
	tempFile, err := os.OpenFile(tempPath, os.O_WRONLY, 0)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "open upload")
		return
	}
	defer tempFile.Close()
	if _, err := tempFile.Seek(upload.OffsetBytes, io.SeekStart); err != nil {
		respondError(w, http.StatusInternalServerError, "seek upload")
		return
	}

	copied, copyErr := io.Copy(tempFile, io.LimitReader(r.Body, remaining+1))
	newOffset := upload.OffsetBytes + copied
	if copied > remaining {
		_ = tempFile.Truncate(upload.OffsetBytes)
		respondError(w, http.StatusRequestEntityTooLarge, "upload exceeds declared length")
		return
	}
	if err := tempFile.Sync(); err != nil {
		respondError(w, http.StatusInternalServerError, "sync upload")
		return
	}
	if err := a.updateUploadOffset(r, currentUser.ID, upload.ID, newOffset); err != nil {
		respondError(w, http.StatusInternalServerError, "record upload offset")
		return
	}
	upload.OffsetBytes = newOffset

	if copyErr != nil {
		setTusHeaders(w)
		w.Header().Set("Upload-Offset", strconv.FormatInt(upload.OffsetBytes, 10))
		respondError(w, http.StatusInternalServerError, "read upload chunk")
		return
	}

	var completed *completedUpload
	if upload.OffsetBytes == upload.LengthBytes {
		completed, err = a.completeUpload(r, currentUser.ID, upload)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "complete upload")
			return
		}
		a.schedulePreview(completed.file, completed.diskPath)
	}

	setTusHeaders(w)
	w.Header().Set("Upload-Offset", strconv.FormatInt(upload.OffsetBytes, 10))
	if completed != nil {
		w.Header().Set("Holdfast-File-ID", completed.file.ID)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleDownloadFile(w http.ResponseWriter, r *http.Request) {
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

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "begin download")
		return
	}
	defer tx.Rollback()

	file, err := a.readOwnedFile(r.Context(), tx, currentUser.ID, fileID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read file")
		return
	}
	folderPath, err := a.folderDiskPath(r.Context(), tx, currentUser.ID, file.FolderID)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "file not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "resolve file path")
		return
	}
	if err := tx.Commit(); err != nil {
		respondError(w, http.StatusInternalServerError, "finish download")
		return
	}

	a.serveFileDownload(w, r, file, filepath.Join(folderPath, file.Name))
}

func (a *App) serveFileDownload(w http.ResponseWriter, r *http.Request, file fileRecord, path string) {
	diskFile, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		respondError(w, http.StatusInternalServerError, "file bytes missing")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "open file")
		return
	}
	defer diskFile.Close()

	stat, err := diskFile.Stat()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "stat file")
		return
	}
	// The Content-Type is attacker-controlled (it comes from the uploader's tus
	// metadata), so a browser must never be allowed to render it as an active
	// document in our origin. nosniff stops content-sniffing, and inline
	// disposition is only honored for a safe media allowlist — an uploaded
	// text/html or SVG is always forced to download, defeating stored XSS.
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// The in-app viewer loads files in <img>/<video>/<iframe> frames, where an
	// attachment disposition would force a download (PDFs especially); it asks
	// for inline explicitly. Plain downloads keep the attachment default.
	disposition := "attachment"
	if r.URL.Query().Get("disposition") == "inline" && inlineSafeContentType(file.ContentType) {
		disposition = "inline"
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(file.SizeBytes, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": file.Name}))
	http.ServeContent(w, r, file.Name, stat.ModTime(), diskFile)
}

// inlineSafeContentType reports whether a file with this declared Content-Type
// may be served with an inline disposition. The list is deliberately narrow:
// media the browser renders passively (images, audio, video) plus PDF. Types
// that can execute script in our origin — text/html, image/svg+xml, XML — are
// excluded, so an uploaded document can only ever be downloaded, never run.
// The same policy covers the anonymous share endpoints: nosniff makes the
// declared type binding (mislabeled bytes fail to parse, they never become
// HTML), and PDF is acceptable because browsers render it in an isolated
// viewer process whose embedded JavaScript cannot reach our origin's DOM or
// cookies. (A sandboxed iframe would be stricter still, but Chromium refuses
// to render PDFs inside sandboxed frames under any token combination.)
func inlineSafeContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	}
	switch mediaType {
	case "application/pdf":
		return true
	}
	switch {
	case mediaType == "image/svg+xml":
		return false
	case strings.HasPrefix(mediaType, "image/"),
		strings.HasPrefix(mediaType, "audio/"),
		strings.HasPrefix(mediaType, "video/"):
		return true
	default:
		return false
	}
}

func (a *App) readUploadSession(r *http.Request, userID string) (uploadSession, error) {
	uploadID := strings.TrimSpace(r.PathValue("id"))
	if uploadID == "" {
		return uploadSession{}, sql.ErrNoRows
	}

	var upload uploadSession
	err := a.db.QueryRowContext(r.Context(), `
SELECT id, user_id, folder_id, original_name, content_type, length_bytes, offset_bytes, completed_file_id
FROM upload_sessions
WHERE id = ? AND user_id = ?`,
		uploadID, userID,
	).Scan(
		&upload.ID,
		&upload.UserID,
		&upload.FolderID,
		&upload.OriginalName,
		&upload.ContentType,
		&upload.LengthBytes,
		&upload.OffsetBytes,
		&upload.CompletedFileID,
	)
	return upload, err
}

func (a *App) updateUploadOffset(r *http.Request, userID, uploadID string, offset int64) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := a.db.ExecContext(r.Context(), `
UPDATE upload_sessions
SET offset_bytes = ?, updated_at = ?
WHERE id = ? AND user_id = ?`,
		offset, now, uploadID, userID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected != 1 {
		return sql.ErrNoRows
	}
	return nil
}

func (a *App) completeUpload(r *http.Request, userID string, upload uploadSession) (*completedUpload, error) {
	tempPath := a.uploadTempPath(userID, upload.ID)
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	folderPath, err := a.folderDiskPath(r.Context(), tx, userID, upload.FolderID)
	if err != nil {
		return nil, err
	}

	finalName, err := a.availableFileName(r.Context(), tx, userID, upload.FolderID, folderPath, upload.OriginalName)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	file := fileRecord{
		ID:          randomID(),
		UserID:      userID,
		FolderID:    upload.FolderID,
		Name:        finalName,
		SizeBytes:   upload.LengthBytes,
		ContentType: upload.ContentType,
	}
	_, err = tx.ExecContext(r.Context(), `
INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		file.ID, file.UserID, file.FolderID, file.Name, file.SizeBytes, file.ContentType, now, now)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(r.Context(), `
UPDATE upload_sessions
SET completed_file_id = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND completed_file_id IS NULL`,
		file.ID, now, upload.ID, userID)
	if err != nil {
		return nil, err
	}

	finalPath := filepath.Join(folderPath, finalName)
	createdFinal := false
	committed := false
	defer func() {
		if createdFinal && !committed {
			_ = os.Remove(finalPath)
		}
	}()
	if err := linkOrCopyExclusive(tempPath, finalPath); err != nil {
		return nil, err
	}
	createdFinal = true
	stat, err := os.Stat(finalPath)
	if err != nil {
		return nil, err
	}
	contentHash, err := defaultHashFile(finalPath)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(r.Context(), `
UPDATE files
SET content_hash = ?, disk_mtime_unix_nano = ?
WHERE id = ? AND user_id = ?`,
		contentHash, stat.ModTime().UTC().UnixNano(), file.ID, userID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	committed = true
	_ = os.Remove(tempPath)
	return &completedUpload{file: file, diskPath: finalPath}, nil
}

func (a *App) availableFileName(ctx context.Context, tx *sql.Tx, userID, folderID, folderPath, requestedName string) (string, error) {
	base, ext := splitFileName(requestedName)
	for i := 0; ; i++ {
		candidate := requestedName
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", base, i, ext)
		}
		available, err := a.fileNameAvailable(ctx, tx, userID, folderID, folderPath, candidate)
		if err != nil {
			return "", err
		}
		if available {
			return candidate, nil
		}
	}
}

func (a *App) fileNameAvailable(ctx context.Context, tx *sql.Tx, userID, folderID, folderPath, name string) (bool, error) {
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

func (a *App) readOwnedFile(ctx context.Context, reader folderReader, userID, fileID string) (fileRecord, error) {
	var file fileRecord
	err := reader.QueryRowContext(ctx, `
SELECT id, user_id, folder_id, name, size_bytes, content_type, created_at, updated_at
FROM files
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		fileID, userID,
	).Scan(&file.ID, &file.UserID, &file.FolderID, &file.Name, &file.SizeBytes, &file.ContentType, &file.CreatedAt, &file.UpdatedAt)
	return file, err
}

func (a *App) uploadLocation(r *http.Request, uploadID string) string {
	base := a.ExternalBaseURL(r)
	base.Path = strings.TrimRight(base.Path, "/") + "/api/uploads/" + url.PathEscape(uploadID)
	base.RawQuery = ""
	base.Fragment = ""
	return base.String()
}

func (a *App) userUploadTempDir(userID string) string {
	return filepath.Join(a.cfg.DataDir, "uploads", userID)
}

func (a *App) uploadTempPath(userID, uploadID string) string {
	return filepath.Join(a.userUploadTempDir(userID), uploadID)
}

func requireTusVersion(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("Tus-Resumable") != tusVersion {
		setTusHeaders(w)
		respondError(w, http.StatusPreconditionFailed, "Tus-Resumable must be 1.0.0")
		return false
	}
	return true
}

func parseUploadLength(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := strings.TrimSpace(r.Header.Get("Upload-Length"))
	if raw == "" {
		respondError(w, http.StatusBadRequest, "Upload-Length is required")
		return 0, false
	}
	length, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || length < 0 {
		respondError(w, http.StatusBadRequest, "Upload-Length is invalid")
		return 0, false
	}
	return length, true
}

func parseUploadOffset(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := strings.TrimSpace(r.Header.Get("Upload-Offset"))
	if raw == "" {
		respondError(w, http.StatusBadRequest, "Upload-Offset is required")
		return 0, false
	}
	offset, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || offset < 0 {
		respondError(w, http.StatusBadRequest, "Upload-Offset is invalid")
		return 0, false
	}
	return offset, true
}

func parseUploadMetadata(w http.ResponseWriter, r *http.Request) (map[string]string, bool) {
	metadata := map[string]string{}
	raw := strings.TrimSpace(r.Header.Get("Upload-Metadata"))
	if raw == "" {
		return metadata, true
	}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, encodedValue, found := strings.Cut(part, " ")
		if !found || key == "" {
			respondError(w, http.StatusBadRequest, "Upload-Metadata is invalid")
			return nil, false
		}
		value, err := base64.StdEncoding.DecodeString(encodedValue)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Upload-Metadata is invalid")
			return nil, false
		}
		metadata[key] = string(value)
	}
	return metadata, true
}

func normalizeFileName(name string) (string, bool) {
	return normalizeFolderName(name)
}

// splitRelativeFolderPath validates and splits the tus `relativePath` metadata
// (the directory portion of a dragged/selected folder upload, e.g.
// "Photos/2024" for a file at "Photos/2024/beach.jpg") into path segments. An
// empty path is valid and yields no segments (a plain, non-folder upload).
func splitRelativeFolderPath(raw string) ([]string, bool) {
	raw = strings.Trim(strings.TrimSpace(raw), "/")
	if raw == "" {
		return nil, true
	}
	parts := strings.Split(raw, "/")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		name, ok := normalizeFolderName(part)
		if !ok {
			return nil, false
		}
		segments = append(segments, name)
	}
	return segments, true
}

// resolveOrCreateFolderPath walks segments under baseFolderID, creating any
// subfolder that doesn't already exist, and returns the id of the leaf
// folder. Concurrent uploads into the same new subfolder (e.g. two files
// racing to create "Photos/2024") are resolved via INSERT ... ON CONFLICT
// DO NOTHING followed by a read, rather than failing on the unique
// (user_id, parent_id, name) index.
func (a *App) resolveOrCreateFolderPath(ctx context.Context, tx *sql.Tx, userID, baseFolderID string, segments []string) (string, error) {
	folderPath, err := a.folderDiskPath(ctx, tx, userID, baseFolderID)
	if err != nil {
		return "", err
	}

	folderID := baseFolderID
	now := time.Now().UTC().Format(time.RFC3339Nano)
	for _, segment := range segments {
		folderPath = filepath.Join(folderPath, segment)
		if err := os.MkdirAll(folderPath, 0o750); err != nil {
			return "", err
		}

		// The conflict target's WHERE clause must match folders_sibling_name_idx
		// (see migrations/005_trash.sql) exactly, or SQLite can't resolve it to
		// that partial index and errors instead of resolving the conflict.
		_, err := tx.ExecContext(ctx, `
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(user_id, parent_id, name) WHERE parent_id IS NOT NULL AND deleted_at IS NULL DO NOTHING`,
			randomID(), userID, folderID, segment, now, now)
		if err != nil {
			return "", err
		}

		var childID string
		if err := tx.QueryRowContext(ctx, `
SELECT id FROM folders
WHERE user_id = ? AND parent_id = ? AND name = ? AND deleted_at IS NULL`,
			userID, folderID, segment,
		).Scan(&childID); err != nil {
			return "", err
		}
		folderID = childID
	}
	return folderID, nil
}

func splitFileName(name string) (string, string) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if base == "" {
		return name, ""
	}
	return base, ext
}

func setTusHeaders(w http.ResponseWriter) {
	w.Header().Set("Tus-Resumable", tusVersion)
}

func linkOrCopyExclusive(src, dst string) error {
	if err := os.Link(src, dst); err == nil {
		return nil
	} else if errors.Is(err, os.ErrExist) {
		return err
	}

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
