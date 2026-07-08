package server

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/shivsarthak/cloud/internal/config"
)

type App struct {
	cfg config.Config
	db  *sql.DB
	mux *http.ServeMux
}

func New(cfg config.Config, database *sql.DB) *App {
	app := &App{
		cfg: cfg,
		db:  database,
		mux: http.NewServeMux(),
	}
	app.routes()
	return app
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mux.ServeHTTP(w, normalizeForwardedRequest(r))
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
	a.mux.HandleFunc("POST /api/bootstrap", a.handleBootstrap)
	a.mux.HandleFunc("POST /api/login", a.handleLogin)
	a.mux.HandleFunc("POST /api/logout", a.handleLogout)
	a.mux.Handle("GET /api/session", a.requireAuth(http.HandlerFunc(a.handleSession)))
	a.mux.Handle("GET /api/users", a.requireAdmin(http.HandlerFunc(a.handleListUsers)))
	a.mux.Handle("POST /api/users", a.requireAdmin(http.HandlerFunc(a.handleCreateUser)))
	a.mux.Handle("DELETE /api/users/{id}", a.requireAdmin(http.HandlerFunc(a.handleDeleteUser)))
	a.mux.Handle("GET /api/folders/{id}", a.requireAuth(http.HandlerFunc(a.handleGetFolder)))
	a.mux.Handle("PATCH /api/folders/{id}", a.requireAuth(http.HandlerFunc(a.handleRenameFolder)))
	a.mux.Handle("POST /api/folders/{id}/folders", a.requireAuth(http.HandlerFunc(a.handleCreateFolder)))
	a.mux.Handle("POST /api/folders/{id}/uploads", a.requireAuth(http.HandlerFunc(a.handleCreateUpload)))
	a.mux.Handle("POST /api/folders/{id}/move", a.requireAuth(http.HandlerFunc(a.handleMoveItems)))
	a.mux.Handle("POST /api/folders/{id}/copy", a.requireAuth(http.HandlerFunc(a.handleCopyItems)))
	a.mux.Handle("HEAD /api/uploads/{id}", a.requireAuth(http.HandlerFunc(a.handleHeadUpload)))
	a.mux.Handle("PATCH /api/uploads/{id}", a.requireAuth(http.HandlerFunc(a.handlePatchUpload)))
	a.mux.Handle("PATCH /api/files/{id}", a.requireAuth(http.HandlerFunc(a.handleRenameFile)))
	a.mux.Handle("GET /api/files/{id}/download", a.requireAuth(http.HandlerFunc(a.handleDownloadFile)))
}

func (a *App) handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
