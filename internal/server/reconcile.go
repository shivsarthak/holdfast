package server

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type hashFileFunc func(string) (string, error)

type ReconcileReport struct {
	UsersScanned      int `json:"users_scanned"`
	FilesScanned      int `json:"files_scanned"`
	FilesSkipped      int `json:"files_skipped"`
	FilesHashed       int `json:"files_hashed"`
	FilesAdded        int `json:"files_added"`
	FilesModified     int `json:"files_modified"`
	FilesRemoved      int `json:"files_removed"`
	MetadataRefreshed int `json:"metadata_refreshed"`
	FoldersAdded      int `json:"folders_added"`
}

type reconcileUserRoot struct {
	userID       string
	rootFolderID string
}

type reconcileFolder struct {
	id       string
	parentID sql.NullString
	name     string
}

type reconcileFile struct {
	id            string
	userID        string
	folderID      string
	name          string
	sizeBytes     int64
	contentType   string
	contentHash   sql.NullString
	diskMtimeNano sql.NullInt64
}

func (a *App) SetReconcileHasher(hashFile hashFileFunc) {
	a.reconcileMu.Lock()
	defer a.reconcileMu.Unlock()

	if hashFile == nil {
		hashFile = defaultHashFile
	}
	a.reconcileHashFile = hashFile
}

func (a *App) Reconcile(ctx context.Context) (ReconcileReport, error) {
	a.reconcileMu.Lock()
	defer a.reconcileMu.Unlock()

	roots, err := a.reconcileUserRoots(ctx)
	if err != nil {
		return ReconcileReport{}, err
	}

	var report ReconcileReport
	for _, root := range roots {
		userReport, err := a.reconcileUser(ctx, root)
		if err != nil {
			return report, err
		}
		report.add(userReport)
	}
	return report, nil
}

func (a *App) handleReconcile(w http.ResponseWriter, r *http.Request) {
	report, err := a.Reconcile(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "reconcile")
		return
	}
	respondJSON(w, http.StatusOK, map[string]ReconcileReport{"reconcile": report})
}

func (a *App) startReconciler(ctx context.Context) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		_, _ = a.Reconcile(ctx)
		if a.cfg.ReconcileInterval <= 0 {
			return
		}

		ticker := time.NewTicker(a.cfg.ReconcileInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _ = a.Reconcile(ctx)
			}
		}
	}()
}

func (a *App) reconcileUserRoots(ctx context.Context) ([]reconcileUserRoot, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT users.id, folders.id
FROM users
JOIN folders ON folders.user_id = users.id AND folders.parent_id IS NULL AND folders.deleted_at IS NULL
ORDER BY users.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roots := []reconcileUserRoot{}
	for rows.Next() {
		var root reconcileUserRoot
		if err := rows.Scan(&root.userID, &root.rootFolderID); err != nil {
			return nil, err
		}
		roots = append(roots, root)
	}
	return roots, rows.Err()
}

func (a *App) reconcileUser(ctx context.Context, root reconcileUserRoot) (ReconcileReport, error) {
	folderIDByRelPath, folderRelPathByID, err := a.reconcileFolderMaps(ctx, root.userID, root.rootFolderID)
	if err != nil {
		return ReconcileReport{}, err
	}
	filesByFolderAndName, err := a.reconcileActiveFiles(ctx, root.userID)
	if err != nil {
		return ReconcileReport{}, err
	}

	report := ReconcileReport{UsersScanned: 1}
	seenFileIDs := map[string]struct{}{}
	userRootPath := a.userRootPath(root.userID)
	if err := filepath.WalkDir(userRootPath, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == userRootPath {
			return nil
		}

		relPath, err := filepath.Rel(userRootPath, path)
		if err != nil {
			return err
		}
		relPath = filepath.Clean(relPath)
		name := entry.Name()
		if entry.IsDir() {
			if _, ok := normalizeFolderName(name); !ok {
				return filepath.SkipDir
			}
			if _, ok := folderIDByRelPath[relPath]; ok {
				return nil
			}
			parentRelPath := filepath.Dir(relPath)
			if parentRelPath == "." {
				parentRelPath = ""
			}
			parentID, ok := folderIDByRelPath[parentRelPath]
			if !ok {
				return filepath.SkipDir
			}
			folderID, err := a.insertReconciledFolder(ctx, root.userID, parentID, name)
			if err != nil {
				return err
			}
			folderIDByRelPath[relPath] = folderID
			folderRelPathByID[folderID] = relPath
			report.FoldersAdded++
			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if _, ok := normalizeFileName(name); !ok {
			return nil
		}
		parentRelPath := filepath.Dir(relPath)
		if parentRelPath == "." {
			parentRelPath = ""
		}
		parentID, ok := folderIDByRelPath[parentRelPath]
		if !ok {
			return nil
		}

		report.FilesScanned++
		key := reconcileFileKey(parentID, name)
		if file, ok := filesByFolderAndName[key]; ok {
			seenFileIDs[file.id] = struct{}{}
			if err := a.reconcileExistingFile(ctx, file, path, info, &report); err != nil {
				return err
			}
			return nil
		}
		if err := a.insertReconciledFile(ctx, root.userID, parentID, name, path, info, &report); err != nil {
			return err
		}
		return nil
	}); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return report, err
		}
	}

	for _, file := range filesByFolderAndName {
		if _, ok := seenFileIDs[file.id]; ok {
			continue
		}
		if _, ok := folderRelPathByID[file.folderID]; !ok {
			continue
		}
		if err := a.markReconciledFileRemoved(ctx, file, &report); err != nil {
			return report, err
		}
	}
	return report, nil
}

func (a *App) reconcileFolderMaps(ctx context.Context, userID, rootFolderID string) (map[string]string, map[string]string, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, parent_id, name
FROM folders
WHERE user_id = ? AND deleted_at IS NULL
ORDER BY parent_id IS NOT NULL, lower(name), name`,
		userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	foldersByParent := map[string][]reconcileFolder{}
	for rows.Next() {
		var folder reconcileFolder
		if err := rows.Scan(&folder.id, &folder.parentID, &folder.name); err != nil {
			return nil, nil, err
		}
		if folder.parentID.Valid {
			foldersByParent[folder.parentID.String] = append(foldersByParent[folder.parentID.String], folder)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	idByRelPath := map[string]string{"": rootFolderID}
	relPathByID := map[string]string{rootFolderID: ""}
	var visit func(string, string)
	visit = func(parentID, parentRelPath string) {
		for _, child := range foldersByParent[parentID] {
			childRelPath := child.name
			if parentRelPath != "" {
				childRelPath = filepath.Join(parentRelPath, child.name)
			}
			idByRelPath[childRelPath] = child.id
			relPathByID[child.id] = childRelPath
			visit(child.id, childRelPath)
		}
	}
	visit(rootFolderID, "")
	return idByRelPath, relPathByID, nil
}

func (a *App) reconcileActiveFiles(ctx context.Context, userID string) (map[string]reconcileFile, error) {
	rows, err := a.db.QueryContext(ctx, `
SELECT id, user_id, folder_id, name, size_bytes, content_type, content_hash, disk_mtime_unix_nano
FROM files
WHERE user_id = ? AND deleted_at IS NULL`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	files := map[string]reconcileFile{}
	for rows.Next() {
		var file reconcileFile
		if err := rows.Scan(
			&file.id,
			&file.userID,
			&file.folderID,
			&file.name,
			&file.sizeBytes,
			&file.contentType,
			&file.contentHash,
			&file.diskMtimeNano,
		); err != nil {
			return nil, err
		}
		files[reconcileFileKey(file.folderID, file.name)] = file
	}
	return files, rows.Err()
}

func (a *App) reconcileExistingFile(ctx context.Context, file reconcileFile, path string, info os.FileInfo, report *ReconcileReport) error {
	mtimeNano := info.ModTime().UTC().UnixNano()
	if file.sizeBytes == info.Size() && file.diskMtimeNano.Valid && file.diskMtimeNano.Int64 == mtimeNano {
		report.FilesSkipped++
		return nil
	}

	hash, err := a.reconcileHashFile(path)
	if err != nil {
		return err
	}
	report.FilesHashed++

	now := time.Now().UTC().Format(time.RFC3339Nano)
	if file.contentHash.Valid && file.contentHash.String == hash {
		_, err := a.db.ExecContext(ctx, `
UPDATE files
SET size_bytes = ?, content_hash = ?, disk_mtime_unix_nano = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
			info.Size(), hash, mtimeNano, file.id, file.userID)
		if err != nil {
			return err
		}
		report.MetadataRefreshed++
		return nil
	}

	_, err = a.db.ExecContext(ctx, `
UPDATE files
SET size_bytes = ?, content_hash = ?, disk_mtime_unix_nano = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		info.Size(), hash, mtimeNano, now, file.id, file.userID)
	if err != nil {
		return err
	}
	if file.contentHash.Valid && file.contentHash.String != "" {
		report.FilesModified++
	} else {
		report.MetadataRefreshed++
	}
	return nil
}

func (a *App) insertReconciledFolder(ctx context.Context, userID, parentID, name string) (string, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	folderID := randomID()
	_, err := a.db.ExecContext(ctx, `
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`,
		folderID, userID, parentID, name, now, now)
	return folderID, err
}

func (a *App) insertReconciledFile(ctx context.Context, userID, folderID, name, path string, info os.FileInfo, report *ReconcileReport) error {
	hash, err := a.reconcileHashFile(path)
	if err != nil {
		return err
	}
	contentType := detectFileContentType(path)
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err = a.db.ExecContext(ctx, `
INSERT INTO files (id, user_id, folder_id, name, size_bytes, content_type, content_hash, disk_mtime_unix_nano, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		randomID(), userID, folderID, name, info.Size(), contentType, hash, info.ModTime().UTC().UnixNano(), now, now)
	if err != nil {
		return err
	}
	report.FilesHashed++
	report.FilesAdded++
	return nil
}

func (a *App) markReconciledFileRemoved(ctx context.Context, file reconcileFile, report *ReconcileReport) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := a.db.ExecContext(ctx, `
UPDATE files
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		now, now, file.id, file.userID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 1 {
		report.FilesRemoved++
	}
	return nil
}

func (report *ReconcileReport) add(other ReconcileReport) {
	report.UsersScanned += other.UsersScanned
	report.FilesScanned += other.FilesScanned
	report.FilesSkipped += other.FilesSkipped
	report.FilesHashed += other.FilesHashed
	report.FilesAdded += other.FilesAdded
	report.FilesModified += other.FilesModified
	report.FilesRemoved += other.FilesRemoved
	report.MetadataRefreshed += other.MetadataRefreshed
	report.FoldersAdded += other.FoldersAdded
}

func reconcileFileKey(folderID, name string) string {
	return folderID + "\x00" + name
}

func defaultHashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func detectFileContentType(path string) string {
	if extType := mime.TypeByExtension(filepath.Ext(path)); extType != "" {
		return extType
	}

	file, err := os.Open(path)
	if err != nil {
		return "application/octet-stream"
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "application/octet-stream"
	}
	if n == 0 {
		return "application/octet-stream"
	}
	return strings.TrimSpace(http.DetectContentType(buffer[:n]))
}
