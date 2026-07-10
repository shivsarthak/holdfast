package server_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/shivsarthak/holdfast/internal/server"
	"github.com/shivsarthak/holdfast/internal/testutil"
)

func TestImageUploadProducesPreviewRetrievableViaAPI(t *testing.T) {
	h := testutil.NewHarness(t)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	body := pngBytes(t, 640, 320)
	uploadLocation := createTusUpload(t, h, alice.RootFolderID, "photo.png", "image/png", int64(len(body)), aliceCookie)
	resp := patchTusUpload(t, uploadLocation, 0, body, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("completed upload missing Holdfast-File-ID")
	}

	previewBody := waitForPreviewResponse(t, h, "/api/files/"+fileID+"/preview", aliceCookie)
	thumb, err := png.Decode(bytes.NewReader(previewBody))
	if err != nil {
		t.Fatalf("decode preview PNG: %v", err)
	}
	if got := thumb.Bounds().Size(); got.X != 256 || got.Y != 128 {
		t.Fatalf("preview size = %dx%d, want 256x128", got.X, got.Y)
	}
}

type fakePreviewer struct {
	mu            sync.Mutex
	generateCalls []server.PreviewInput
	previewCalls  []server.PreviewFile
	generateErr   error
	previewAsset  server.PreviewAsset
	previewErr    error
	generated     chan struct{}
}

func newFakePreviewer() *fakePreviewer {
	return &fakePreviewer{generated: make(chan struct{}, 8)}
}

func (p *fakePreviewer) Generate(_ context.Context, input server.PreviewInput) error {
	p.mu.Lock()
	p.generateCalls = append(p.generateCalls, input)
	p.mu.Unlock()
	select {
	case p.generated <- struct{}{}:
	default:
	}
	return p.generateErr
}

func (p *fakePreviewer) Preview(_ context.Context, file server.PreviewFile) (server.PreviewAsset, error) {
	p.mu.Lock()
	p.previewCalls = append(p.previewCalls, file)
	asset := p.previewAsset
	err := p.previewErr
	p.mu.Unlock()
	if err != nil {
		return server.PreviewAsset{}, err
	}
	return asset, nil
}

func (p *fakePreviewer) generateCallCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.generateCalls)
}

func (p *fakePreviewer) previewCallCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.previewCalls)
}

func TestUploadSchedulesPreviewAsyncAndIgnoresPreviewFailure(t *testing.T) {
	previewer := newFakePreviewer()
	previewer.generateErr = errors.New("preview failed")
	h := testutil.NewHarness(t)
	h.App.SetPreviewer(previewer)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	body := []byte("uploaded bytes survive preview failure")
	uploadLocation := createTusUpload(t, h, alice.RootFolderID, "photo.png", "image/png", int64(len(body)), aliceCookie)
	resp := patchTusUpload(t, uploadLocation, 0, body, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("completed upload missing Holdfast-File-ID")
	}

	input := waitForPreviewGenerate(t, previewer)
	if input.File.ID != fileID || input.File.UserID != alice.ID || input.File.Name != "photo.png" || input.File.ContentType != "image/png" {
		t.Fatalf("preview input = %#v, want uploaded File", input.File)
	}
	if _, err := os.Stat(input.SourcePath); err != nil {
		t.Fatalf("preview source path does not exist: %v", err)
	}
	assertDownloadBytes(t, h, "/api/files/"+fileID+"/download", aliceCookie, body)
}

func TestFilePreviewAPIUsesCachedAssetWithoutRegeneration(t *testing.T) {
	previewer := newFakePreviewer()
	h := testutil.NewHarness(t)
	h.App.SetPreviewer(previewer)
	bootstrapAdmin(t, h)
	adminCookie := loginUser(t, h, "admin", "correct horse battery staple")
	alice := createUser(t, h, adminCookie, "alice", "alice password")
	aliceCookie := loginUser(t, h, "alice", "alice password")

	body := []byte("file bytes")
	uploadLocation := createTusUpload(t, h, alice.RootFolderID, "report.pdf", "application/pdf", int64(len(body)), aliceCookie)
	resp := patchTusUpload(t, uploadLocation, 0, body, aliceCookie)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("PATCH status = %d, want %d; body %s", resp.StatusCode, http.StatusNoContent, readBody(t, resp))
	}
	fileID := resp.Header.Get("Holdfast-File-ID")
	if fileID == "" {
		t.Fatalf("completed upload missing Holdfast-File-ID")
	}
	waitForPreviewGenerate(t, previewer)

	previewPath := filepath.Join(h.DataDir, "cached-preview.png")
	previewBytes := []byte("cached preview bytes")
	if err := os.WriteFile(previewPath, previewBytes, 0o640); err != nil {
		t.Fatalf("write preview fixture: %v", err)
	}
	previewer.mu.Lock()
	previewer.previewAsset = server.PreviewAsset{Path: previewPath, ContentType: "image/png", Name: "preview.png"}
	previewer.mu.Unlock()

	for i := 0; i < 2; i++ {
		resp := getWithCookie(t, h, "/api/files/"+fileID+"/preview", aliceCookie)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("preview status = %d, want %d; body %s", resp.StatusCode, http.StatusOK, readBody(t, resp))
		}
		got, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("read preview response: %v", err)
		}
		if !bytes.Equal(got, previewBytes) {
			t.Fatalf("preview bytes = %q, want %q", got, previewBytes)
		}
	}
	if got := previewer.generateCallCount(); got != 1 {
		t.Fatalf("Generate calls = %d, want exactly upload-time generation", got)
	}
	if got := previewer.previewCallCount(); got != 2 {
		t.Fatalf("Preview calls = %d, want one per API request", got)
	}
}

func waitForPreviewGenerate(t *testing.T, previewer *fakePreviewer) server.PreviewInput {
	t.Helper()
	select {
	case <-previewer.generated:
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for preview generation")
	}
	previewer.mu.Lock()
	defer previewer.mu.Unlock()
	return previewer.generateCalls[len(previewer.generateCalls)-1]
}

func waitForPreviewResponse(t *testing.T, h *testutil.Harness, path string, cookie *http.Cookie) []byte {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		resp := getWithCookie(t, h, path, cookie)
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("read preview response: %v", err)
		}
		if resp.StatusCode == http.StatusOK {
			contentType := resp.Header.Get("Content-Type")
			if contentType != "image/png" {
				t.Fatalf("preview Content-Type = %q, want image/png", contentType)
			}
			return body
		}
		if resp.StatusCode != http.StatusNotFound || time.Now().After(deadline) {
			t.Fatalf("preview status = %d, want eventual %d; body %s", resp.StatusCode, http.StatusOK, string(body))
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func pngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 255), G: uint8(y % 255), B: 80, A: 255})
		}
	}
	var body bytes.Buffer
	if err := png.Encode(&body, img); err != nil {
		t.Fatalf("encode PNG: %v", err)
	}
	return body.Bytes()
}
