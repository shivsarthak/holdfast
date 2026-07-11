package server

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	previewMaxDimension = 256
	previewCommandLimit = 30 * time.Second
)

var ErrPreviewNotReady = errors.New("preview not ready")

type PreviewFile struct {
	ID          string
	UserID      string
	FolderID    string
	Name        string
	SizeBytes   int64
	ContentType string
}

type PreviewInput struct {
	File       PreviewFile
	SourcePath string
}

type PreviewAsset struct {
	Path        string
	ContentType string
	Name        string
}

type Previewer interface {
	Generate(context.Context, PreviewInput) error
	Preview(context.Context, PreviewFile) (PreviewAsset, error)
}

type DiskPreviewer struct {
	dataDir      string
	ffmpegPath   string
	pdftoppmPath string
	commandLimit time.Duration
}

func NewDiskPreviewer(dataDir string) *DiskPreviewer {
	ffmpegPath, _ := exec.LookPath("ffmpeg")
	pdftoppmPath, _ := exec.LookPath("pdftoppm")
	return &DiskPreviewer{
		dataDir:      dataDir,
		ffmpegPath:   ffmpegPath,
		pdftoppmPath: pdftoppmPath,
		commandLimit: previewCommandLimit,
	}
}

func (a *App) handleGetFilePreview(w http.ResponseWriter, r *http.Request) {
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
		respondError(w, http.StatusInternalServerError, "begin preview")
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
	if err := tx.Commit(); err != nil {
		respondError(w, http.StatusInternalServerError, "finish preview")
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

func (a *App) servePreviewAsset(w http.ResponseWriter, r *http.Request, asset PreviewAsset) {
	previewFile, err := os.Open(asset.Path)
	if errors.Is(err, os.ErrNotExist) {
		respondError(w, http.StatusNotFound, "preview not ready")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "open preview")
		return
	}
	defer previewFile.Close()

	stat, err := previewFile.Stat()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "stat preview")
		return
	}
	contentType := asset.ContentType
	if contentType == "" {
		contentType = mime.TypeByExtension(filepath.Ext(asset.Path))
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	name := asset.Name
	if name == "" {
		name = filepath.Base(asset.Path)
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Previews include SVG type icons, and image/svg+xml can carry script when
	// rendered as a document. The assets are server-generated, but if a preview
	// URL is ever opened top-level (or the asset store is ever compromised),
	// this CSP keeps it inert: no scripts, no subresources, sandboxed.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	w.Header().Set("Content-Length", strconv.FormatInt(stat.Size(), 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name}))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, name, stat.ModTime(), previewFile)
}

func (a *App) schedulePreview(file fileRecord, sourcePath string) {
	previewer := a.previewer
	if previewer == nil {
		return
	}
	input := PreviewInput{
		File:       previewFileFromRecord(file),
		SourcePath: sourcePath,
	}
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		_ = previewer.Generate(a.ctx, input)
	}()
}

func previewFileFromRecord(file fileRecord) PreviewFile {
	return PreviewFile{
		ID:          file.ID,
		UserID:      file.UserID,
		FolderID:    file.FolderID,
		Name:        file.Name,
		SizeBytes:   file.SizeBytes,
		ContentType: file.ContentType,
	}
}

func (p *DiskPreviewer) Generate(ctx context.Context, input PreviewInput) error {
	if _, err := p.Preview(ctx, input.File); err == nil {
		return nil
	} else if !errors.Is(err, ErrPreviewNotReady) {
		return err
	}

	if err := os.MkdirAll(p.previewDir(input.File.UserID), 0o750); err != nil {
		return err
	}

	switch classifyPreview(input.File) {
	case "image":
		if err := p.generateImageThumbnail(input.SourcePath, p.previewPath(input.File.UserID, input.File.ID, ".png")); err != nil {
			if iconErr := p.writeTypeIcon(input.File); iconErr != nil {
				return errors.Join(err, iconErr)
			}
			return err
		}
		return nil
	case "video":
		if p.ffmpegPath == "" {
			return p.writeTypeIcon(input.File)
		}
		if err := p.generateVideoThumbnail(ctx, input.SourcePath, p.previewPath(input.File.UserID, input.File.ID, ".png")); err != nil {
			if iconErr := p.writeTypeIcon(input.File); iconErr != nil {
				return errors.Join(err, iconErr)
			}
			return err
		}
		return nil
	case "pdf":
		if p.pdftoppmPath == "" {
			return p.writeTypeIcon(input.File)
		}
		if err := p.generatePDFPreview(ctx, input.SourcePath, p.previewPath(input.File.UserID, input.File.ID, ".png")); err != nil {
			if iconErr := p.writeTypeIcon(input.File); iconErr != nil {
				return errors.Join(err, iconErr)
			}
			return err
		}
		return nil
	default:
		return p.writeTypeIcon(input.File)
	}
}

func (p *DiskPreviewer) Preview(_ context.Context, file PreviewFile) (PreviewAsset, error) {
	pngPath := p.previewPath(file.UserID, file.ID, ".png")
	if regularFileExists(pngPath) {
		return PreviewAsset{
			Path:        pngPath,
			ContentType: "image/png",
			Name:        file.ID + ".png",
		}, nil
	}

	svgPath := p.previewPath(file.UserID, file.ID, ".svg")
	if regularFileExists(svgPath) {
		return PreviewAsset{
			Path:        svgPath,
			ContentType: "image/svg+xml",
			Name:        file.ID + ".svg",
		}, nil
	}
	return PreviewAsset{}, ErrPreviewNotReady
}

func (p *DiskPreviewer) generateImageThumbnail(sourcePath, targetPath string) error {
	source, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer source.Close()

	img, _, err := image.Decode(source)
	if err != nil {
		return err
	}
	return writePNGAtomic(targetPath, resizeNearest(img, previewMaxDimension))
}

func (p *DiskPreviewer) generateVideoThumbnail(ctx context.Context, sourcePath, targetPath string) error {
	return p.runPreviewCommand(ctx, targetPath, p.ffmpegPath,
		"-hide_banner",
		"-loglevel", "error",
		"-y",
		"-i", sourcePath,
		"-frames:v", "1",
		"-vf", "thumbnail,scale=256:-2",
		targetPath,
	)
}

func (p *DiskPreviewer) generatePDFPreview(ctx context.Context, sourcePath, targetPath string) error {
	if p.pdftoppmPath == "" {
		return ErrPreviewNotReady
	}
	limit := p.commandLimit
	if limit <= 0 {
		limit = previewCommandLimit
	}
	commandCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	tmpPath := targetPath + "." + randomID() + ".tmp.png"
	tmpPrefix := strings.TrimSuffix(tmpPath, filepath.Ext(tmpPath))
	defer os.Remove(tmpPath)

	output, err := exec.CommandContext(commandCtx, p.pdftoppmPath,
		"-f", "1",
		"-singlefile",
		"-png",
		"-scale-to", strconv.Itoa(previewMaxDimension),
		sourcePath,
		tmpPrefix,
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s preview: %w: %s", filepath.Base(p.pdftoppmPath), err, strings.TrimSpace(string(output)))
	}
	if !regularFileExists(tmpPath) {
		return fmt.Errorf("%s preview did not create output", filepath.Base(p.pdftoppmPath))
	}
	return os.Rename(tmpPath, targetPath)
}

func (p *DiskPreviewer) runPreviewCommand(ctx context.Context, targetPath, command string, args ...string) error {
	if command == "" {
		return ErrPreviewNotReady
	}
	limit := p.commandLimit
	if limit <= 0 {
		limit = previewCommandLimit
	}
	commandCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()

	tmpPath := targetPath + "." + randomID() + ".tmp.png"
	for i, arg := range args {
		if arg == targetPath {
			args[i] = tmpPath
		}
	}
	defer os.Remove(tmpPath)

	output, err := exec.CommandContext(commandCtx, command, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s preview: %w: %s", filepath.Base(command), err, strings.TrimSpace(string(output)))
	}
	if !regularFileExists(tmpPath) {
		return fmt.Errorf("%s preview did not create output", filepath.Base(command))
	}
	return os.Rename(tmpPath, targetPath)
}

func (p *DiskPreviewer) writeTypeIcon(file PreviewFile) error {
	label, fill := typeIconLabelAndFill(file)
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256" role="img" aria-label="%s preview"><rect width="256" height="256" rx="24" fill="%s"/><path d="M72 40h78l34 34v142H72z" fill="#ffffff" opacity=".9"/><path d="M150 40v34h34" fill="#d9e2ec"/><text x="128" y="156" text-anchor="middle" font-family="Arial,sans-serif" font-size="42" font-weight="700" fill="#253041">%s</text></svg>`, label, fill, label)
	return writeFileAtomic(p.previewPath(file.UserID, file.ID, ".svg"), []byte(svg), 0o640)
}

func (p *DiskPreviewer) previewDir(userID string) string {
	return filepath.Join(p.dataDir, "previews", userID)
}

func (p *DiskPreviewer) previewPath(userID, fileID, ext string) string {
	return filepath.Join(p.previewDir(userID), fileID+ext)
}

func classifyPreview(file PreviewFile) string {
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(file.ContentType, ";")[0]))
	ext := strings.ToLower(filepath.Ext(file.Name))
	switch {
	case strings.HasPrefix(contentType, "image/") && contentType != "image/svg+xml":
		return "image"
	case strings.HasPrefix(contentType, "video/"):
		return "video"
	case contentType == "application/pdf":
		return "pdf"
	case ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif":
		return "image"
	case ext == ".mp4" || ext == ".mov" || ext == ".m4v" || ext == ".webm" || ext == ".avi" || ext == ".mkv":
		return "video"
	case ext == ".pdf":
		return "pdf"
	default:
		return "file"
	}
}

func typeIconLabelAndFill(file PreviewFile) (string, string) {
	switch classifyPreview(file) {
	case "image":
		return "IMG", "#4f7cac"
	case "video":
		return "VID", "#9b5de5"
	case "pdf":
		return "PDF", "#d1495b"
	default:
		return "FILE", "#607d8b"
	}
}

func resizeNearest(src image.Image, maxDimension int) image.Image {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return src
	}
	targetWidth := width
	targetHeight := height
	if width > maxDimension || height > maxDimension {
		if width >= height {
			targetWidth = maxDimension
			targetHeight = max(1, height*maxDimension/width)
		} else {
			targetHeight = maxDimension
			targetWidth = max(1, width*maxDimension/height)
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
	for y := 0; y < targetHeight; y++ {
		sourceY := bounds.Min.Y + y*height/targetHeight
		for x := 0; x < targetWidth; x++ {
			sourceX := bounds.Min.X + x*width/targetWidth
			dst.Set(x, y, src.At(sourceX, sourceY))
		}
	}
	return dst
}

func writePNGAtomic(path string, img image.Image) error {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		return err
	}
	return writeFileAtomic(path, encoded.Bytes(), 0o640)
}

func writeFileAtomic(path string, body []byte, perm os.FileMode) error {
	tmpPath := path + "." + randomID() + ".tmp"
	if err := os.WriteFile(tmpPath, body, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func regularFileExists(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && stat.Mode().IsRegular()
}
