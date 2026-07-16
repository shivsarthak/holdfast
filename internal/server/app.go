package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/shivsarthak/holdfast/internal/config"
)

type App struct {
	cfg config.Config
	db  *sql.DB
	mux *http.ServeMux
	// handler is the mux wrapped in response middleware (JSON gzip).
	handler http.Handler

	ctx    context.Context
	cancel func()
	wg     sync.WaitGroup

	previewer Previewer

	reconcileMu       sync.Mutex
	reconcileHashFile hashFileFunc

	// passwordHashGate bounds how many Argon2id derivations run at once. Each
	// costs ~64 MB, and the login/bootstrap endpoints are unauthenticated, so
	// without a cap a flood of requests is a cheap memory-exhaustion DoS.
	passwordHashGate chan struct{}
}

const maxConcurrentPasswordHashes = 4

func New(cfg config.Config, database *sql.DB) *App {
	ctx, cancel := context.WithCancel(context.Background())
	app := &App{
		cfg:       cfg,
		db:        database,
		mux:       http.NewServeMux(),
		ctx:       ctx,
		cancel:    cancel,
		previewer: NewDiskPreviewer(cfg.DataDir),

		passwordHashGate: make(chan struct{}, maxConcurrentPasswordHashes),
	}
	app.reconcileHashFile = defaultHashFile
	app.routes()
	app.handler = gzipJSON(app.mux)
	app.startTrashPurger(ctx)
	app.startReconciler(ctx)
	return app
}

func (a *App) Close() {
	if a.cancel != nil {
		a.cancel()
	}
	a.wg.Wait()
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setSecurityHeaders(w)
	a.handler.ServeHTTP(w, normalizeForwardedRequest(r))
}

// setSecurityHeaders applies conservative, app-wide response hardening. It
// avoids a strict Content-Security-Policy (which would need to be tuned against
// the SvelteKit bundle's inline styles) and sticks to headers that are safe for
// every response: block content sniffing, keep framing same-origin, and never
// leak share-link tokens (which travel in the URL path) via the Referer header.
func setSecurityHeaders(w http.ResponseWriter) {
	header := w.Header()
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("X-Frame-Options", "SAMEORIGIN")
	header.Set("Referrer-Policy", "no-referrer")
}

func (a *App) Handle(pattern string, handler http.Handler) {
	a.mux.Handle(pattern, handler)
}

func (a *App) Config() config.Config {
	return a.cfg
}

func (a *App) DB() *sql.DB {
	return a.db
}

func (a *App) SetPreviewer(previewer Previewer) {
	a.previewer = previewer
}

func (a *App) ExternalBaseURL(r *http.Request) *url.URL {
	if a.cfg.PublicBaseURLConfigured {
		return cloneURL(a.cfg.PublicBaseURL)
	}
	return requestBaseURL(r, a.cfg.PublicBaseURL)
}

func (a *App) IsSecureRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	return strings.EqualFold(r.URL.Scheme, "https")
}

func (a *App) ShouldUseSecureCookies(r *http.Request) bool {
	if a.cfg.PublicBaseURLConfigured && strings.EqualFold(a.cfg.PublicBaseURL.Scheme, "https") {
		return true
	}
	return a.IsSecureRequest(r)
}

func (a *App) routes() {
	a.mux.HandleFunc("GET /healthz", a.handleHealthz)
	a.mux.HandleFunc("GET /api/bootstrap", a.handleBootstrapStatus)
	a.mux.HandleFunc("POST /api/bootstrap", a.handleBootstrap)
	a.mux.HandleFunc("POST /api/login", a.handleLogin)
	a.mux.HandleFunc("POST /api/logout", a.handleLogout)
	a.mux.Handle("GET /api/session", a.requireAuth(http.HandlerFunc(a.handleSession)))
	a.mux.Handle("GET /api/users", a.requireAdmin(http.HandlerFunc(a.handleListUsers)))
	a.mux.Handle("POST /api/users", a.requireAdmin(http.HandlerFunc(a.handleCreateUser)))
	a.mux.Handle("DELETE /api/users/{id}", a.requireAdmin(http.HandlerFunc(a.handleDeleteUser)))
	a.mux.Handle("POST /api/admin/reconcile", a.requireAdmin(http.HandlerFunc(a.handleReconcile)))
	a.mux.Handle("GET /api/search", a.requireAuth(http.HandlerFunc(a.handleSearch)))
	a.mux.Handle("GET /api/storage-usage", a.requireAuth(http.HandlerFunc(a.handleStorageUsage)))
	a.mux.Handle("GET /api/folders/{id}", a.requireAuth(http.HandlerFunc(a.handleGetFolder)))
	a.mux.Handle("PATCH /api/folders/{id}", a.requireAuth(http.HandlerFunc(a.handleRenameFolder)))
	a.mux.Handle("DELETE /api/folders/{id}", a.requireAuth(http.HandlerFunc(a.handleDeleteFolder)))
	a.mux.Handle("POST /api/folders/{id}/folders", a.requireAuth(http.HandlerFunc(a.handleCreateFolder)))
	a.mux.Handle("POST /api/folders/{id}/uploads", a.requireAuth(http.HandlerFunc(a.handleCreateUpload)))
	a.mux.Handle("POST /api/folders/{id}/move", a.requireAuth(http.HandlerFunc(a.handleMoveItems)))
	a.mux.Handle("POST /api/folders/{id}/copy", a.requireAuth(http.HandlerFunc(a.handleCopyItems)))
	a.mux.Handle("POST /api/folders/{id}/share-links", a.requireAuth(http.HandlerFunc(a.handleCreateFolderShareLink)))
	a.mux.Handle("GET /api/folders/{id}/share-links", a.requireAuth(http.HandlerFunc(a.handleListFolderShareLinks)))
	a.mux.Handle("GET /api/trash", a.requireAuth(http.HandlerFunc(a.handleListTrash)))
	a.mux.Handle("DELETE /api/trash", a.requireAuth(http.HandlerFunc(a.handleEmptyTrash)))
	a.mux.Handle("POST /api/trash/files/{id}/restore", a.requireAuth(http.HandlerFunc(a.handleRestoreFile)))
	a.mux.Handle("POST /api/trash/folders/{id}/restore", a.requireAuth(http.HandlerFunc(a.handleRestoreFolder)))
	a.mux.Handle("GET /api/share-links", a.requireAuth(http.HandlerFunc(a.handleListAllShareLinks)))
	a.mux.Handle("GET /api/share-links/{token}", http.HandlerFunc(a.handleResolveShareLink))
	a.mux.Handle("DELETE /api/share-links/{id}", a.requireAuth(http.HandlerFunc(a.handleRevokeShareLink)))
	a.mux.Handle("PUT /api/share-links/{id}/password", a.requireAuth(http.HandlerFunc(a.handleSetShareLinkPassword)))
	a.mux.Handle("POST /api/share-links/{token}/unlock", http.HandlerFunc(a.handleUnlockShareLink))
	a.mux.Handle("GET /api/share-links/{token}/download", http.HandlerFunc(a.handleDownloadSharedLinkFile))
	a.mux.Handle("GET /api/share-links/{token}/files/{id}/download", http.HandlerFunc(a.handleDownloadSharedFile))
	a.mux.Handle("GET /api/share-links/{token}/files/{id}/preview", http.HandlerFunc(a.handleGetSharedFilePreview))
	a.mux.Handle("GET /api/share-links/{token}/folders/{id}", http.HandlerFunc(a.handleListSharedFolder))
	a.mux.Handle("HEAD /api/uploads/{id}", a.requireAuth(http.HandlerFunc(a.handleHeadUpload)))
	a.mux.Handle("PATCH /api/uploads/{id}", a.requireAuth(http.HandlerFunc(a.handlePatchUpload)))
	a.mux.Handle("PATCH /api/files/{id}", a.requireAuth(http.HandlerFunc(a.handleRenameFile)))
	a.mux.Handle("DELETE /api/files/{id}", a.requireAuth(http.HandlerFunc(a.handleDeleteFile)))
	a.mux.Handle("GET /api/files/{id}/preview", a.requireAuth(http.HandlerFunc(a.handleGetFilePreview)))
	a.mux.Handle("GET /api/files/{id}/download", a.requireAuth(http.HandlerFunc(a.handleDownloadFile)))
	a.mux.Handle("POST /api/files/{id}/share-links", a.requireAuth(http.HandlerFunc(a.handleCreateFileShareLink)))
	a.mux.Handle("GET /api/files/{id}/share-links", a.requireAuth(http.HandlerFunc(a.handleListFileShareLinks)))
	a.mux.Handle("/", embeddedFrontendHandler())
}

func (a *App) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
