package testutil

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/shivsarthak/holdfast/internal/config"
	"github.com/shivsarthak/holdfast/internal/db"
	"github.com/shivsarthak/holdfast/internal/server"
)

type Harness struct {
	T       testing.TB
	Config  config.Config
	App     *server.App
	DB      *sql.DB
	Server  *httptest.Server
	DataDir string
}

type Option func(*config.Config)

func NewHarness(t testing.TB, opts ...Option) *Harness {
	t.Helper()

	dataDir := t.TempDir()
	cfg := config.Config{
		Port:          "0",
		DataDir:       dataDir,
		DBPath:        filepath.Join(dataDir, config.DBFileName),
		PublicBaseURL: mustParseURL(t, "http://example.test"),
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	database, err := db.Open(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	app := server.New(cfg, database)
	testServer := httptest.NewServer(app)

	t.Cleanup(func() {
		testServer.Close()
		app.Close()
		if err := database.Close(); err != nil {
			t.Fatalf("close test database: %v", err)
		}
	})

	return &Harness{
		T:       t,
		Config:  cfg,
		App:     app,
		DB:      database,
		Server:  testServer,
		DataDir: dataDir,
	}
}

func WithPublicBaseURL(raw string) Option {
	return func(cfg *config.Config) {
		cfg.PublicBaseURL = mustParseURL(nil, raw)
		cfg.PublicBaseURLConfigured = true
	}
}

func (h *Harness) Client() *http.Client {
	return h.Server.Client()
}

func (h *Harness) URL(path string) string {
	return h.Server.URL + path
}

func mustParseURL(t testing.TB, raw string) *url.URL {
	if t != nil {
		t.Helper()
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		if t == nil {
			panic(err)
		}
		t.Fatalf("parse url %q: %v", raw, err)
	}
	return parsed
}
