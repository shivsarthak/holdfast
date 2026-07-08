package server

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDiskPreviewerGeneratesAndCachesImageThumbnail(t *testing.T) {
	dataDir := t.TempDir()
	sourcePath := filepath.Join(dataDir, "source.png")
	writePNGFixture(t, sourcePath, 640, 320)

	previewer := &DiskPreviewer{dataDir: dataDir}
	file := PreviewFile{
		ID:          "file1",
		UserID:      "user1",
		Name:        "source.png",
		SizeBytes:   1,
		ContentType: "image/png",
	}
	if err := previewer.Generate(context.Background(), PreviewInput{File: file, SourcePath: sourcePath}); err != nil {
		t.Fatalf("Generate image preview: %v", err)
	}

	asset, err := previewer.Preview(context.Background(), file)
	if err != nil {
		t.Fatalf("Preview image: %v", err)
	}
	if asset.ContentType != "image/png" {
		t.Fatalf("preview content type = %q, want image/png", asset.ContentType)
	}
	thumbFile, err := os.Open(asset.Path)
	if err != nil {
		t.Fatalf("open thumbnail: %v", err)
	}
	defer thumbFile.Close()
	thumb, err := png.Decode(thumbFile)
	if err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
	if got := thumb.Bounds().Size(); got.X != 256 || got.Y != 128 {
		t.Fatalf("thumbnail size = %dx%d, want 256x128", got.X, got.Y)
	}

	if err := os.WriteFile(sourcePath, []byte("not an image"), 0o640); err != nil {
		t.Fatalf("corrupt source: %v", err)
	}
	if err := previewer.Generate(context.Background(), PreviewInput{File: file, SourcePath: sourcePath}); err != nil {
		t.Fatalf("Generate cached image preview should not regenerate: %v", err)
	}
}

func TestDiskPreviewerDegradesToTypeIconsWhenToolsAreAbsent(t *testing.T) {
	dataDir := t.TempDir()
	sourcePath := filepath.Join(dataDir, "source.bin")
	if err := os.WriteFile(sourcePath, []byte("bytes"), 0o640); err != nil {
		t.Fatalf("write source: %v", err)
	}
	previewer := &DiskPreviewer{dataDir: dataDir}

	for _, tc := range []struct {
		name        string
		file        PreviewFile
		wantContent string
	}{
		{
			name:        "video",
			file:        PreviewFile{ID: "video1", UserID: "user1", Name: "clip.mp4", ContentType: "video/mp4"},
			wantContent: "VID",
		},
		{
			name:        "pdf",
			file:        PreviewFile{ID: "pdf1", UserID: "user1", Name: "paper.pdf", ContentType: "application/pdf"},
			wantContent: "PDF",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := previewer.Generate(context.Background(), PreviewInput{File: tc.file, SourcePath: sourcePath}); err != nil {
				t.Fatalf("Generate fallback preview: %v", err)
			}
			asset, err := previewer.Preview(context.Background(), tc.file)
			if err != nil {
				t.Fatalf("Preview fallback: %v", err)
			}
			if asset.ContentType != "image/svg+xml" {
				t.Fatalf("fallback content type = %q, want image/svg+xml", asset.ContentType)
			}
			body, err := os.ReadFile(asset.Path)
			if err != nil {
				t.Fatalf("read fallback icon: %v", err)
			}
			if !strings.Contains(string(body), tc.wantContent) {
				t.Fatalf("fallback icon = %q, want label %q", string(body), tc.wantContent)
			}
		})
	}
}

func TestDiskPreviewerUsesAvailableVideoAndPDFTools(t *testing.T) {
	dataDir := t.TempDir()
	fixturePath := filepath.Join(dataDir, "fixture.png")
	writePNGFixture(t, fixturePath, 64, 64)
	t.Setenv("FAKE_PREVIEW_PNG", fixturePath)

	ffmpegPath := writeFakeTool(t, dataDir, "ffmpeg", `#!/bin/sh
for last
do
	:
done
cp "$FAKE_PREVIEW_PNG" "$last"
`)
	pdftoppmPath := writeFakeTool(t, dataDir, "pdftoppm", `#!/bin/sh
for last
do
	:
done
cp "$FAKE_PREVIEW_PNG" "$last.png"
`)

	sourcePath := filepath.Join(dataDir, "source.bin")
	if err := os.WriteFile(sourcePath, []byte("bytes"), 0o640); err != nil {
		t.Fatalf("write source: %v", err)
	}
	previewer := &DiskPreviewer{
		dataDir:      dataDir,
		ffmpegPath:   ffmpegPath,
		pdftoppmPath: pdftoppmPath,
		commandLimit: time.Second,
	}

	for _, tc := range []struct {
		name string
		file PreviewFile
	}{
		{name: "video", file: PreviewFile{ID: "video1", UserID: "user1", Name: "clip.mp4", ContentType: "video/mp4"}},
		{name: "pdf", file: PreviewFile{ID: "pdf1", UserID: "user1", Name: "paper.pdf", ContentType: "application/pdf"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := previewer.Generate(context.Background(), PreviewInput{File: tc.file, SourcePath: sourcePath}); err != nil {
				t.Fatalf("Generate tool preview: %v", err)
			}
			asset, err := previewer.Preview(context.Background(), tc.file)
			if err != nil {
				t.Fatalf("Preview tool output: %v", err)
			}
			if asset.ContentType != "image/png" {
				t.Fatalf("tool output content type = %q, want image/png", asset.ContentType)
			}
			if _, err := os.Stat(asset.Path); err != nil {
				t.Fatalf("stat tool output: %v", err)
			}
		})
	}
}

func writePNGFixture(t *testing.T, path string, width, height int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 120, A: 255})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create PNG fixture: %v", err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatalf("encode PNG fixture: %v", err)
	}
}

func writeFakeTool(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake %s: %v", name, err)
	}
	return path
}
