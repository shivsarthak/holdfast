package config

import (
	"path/filepath"
	"testing"
)

func TestLoadFromEnvDefaults(t *testing.T) {
	cfg, err := LoadFromEnv(func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.Port != DefaultPort {
		t.Fatalf("Port = %q, want %q", cfg.Port, DefaultPort)
	}
	if cfg.DataDir != DefaultDataDir {
		t.Fatalf("DataDir = %q, want %q", cfg.DataDir, DefaultDataDir)
	}
	if cfg.DBPath != filepath.Join(DefaultDataDir, DBFileName) {
		t.Fatalf("DBPath = %q", cfg.DBPath)
	}
	if got := cfg.PublicBaseURL.String(); got != "http://localhost:8080" {
		t.Fatalf("PublicBaseURL = %q", got)
	}
	if cfg.PublicBaseURLConfigured {
		t.Fatal("PublicBaseURLConfigured = true, want false")
	}
	if cfg.TrashRetention != DefaultTrashRetention {
		t.Fatalf("TrashRetention = %s, want %s", cfg.TrashRetention, DefaultTrashRetention)
	}
	if cfg.TrashPurgeInterval != DefaultTrashPurgeInterval {
		t.Fatalf("TrashPurgeInterval = %s, want %s", cfg.TrashPurgeInterval, DefaultTrashPurgeInterval)
	}
	if cfg.ReconcileInterval != DefaultReconcileInterval {
		t.Fatalf("ReconcileInterval = %s, want %s", cfg.ReconcileInterval, DefaultReconcileInterval)
	}
}

func TestLoadFromEnvOverrides(t *testing.T) {
	values := map[string]string{
		EnvPort:               "9090",
		EnvDataDir:            "/tmp/holdfast-data",
		EnvPublicBaseURL:      "https://holdfast.example/base/",
		EnvTrashRetention:     "24h",
		EnvTrashPurgeInterval: "5m",
		EnvReconcileInterval:  "10m",
	}

	cfg, err := LoadFromEnv(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.Port != "9090" {
		t.Fatalf("Port = %q", cfg.Port)
	}
	if cfg.DataDir != "/tmp/holdfast-data" {
		t.Fatalf("DataDir = %q", cfg.DataDir)
	}
	if cfg.DBPath != filepath.Join("/tmp/holdfast-data", DBFileName) {
		t.Fatalf("DBPath = %q", cfg.DBPath)
	}
	if got := cfg.PublicBaseURL.String(); got != "https://holdfast.example/base" {
		t.Fatalf("PublicBaseURL = %q", got)
	}
	if !cfg.PublicBaseURLConfigured {
		t.Fatal("PublicBaseURLConfigured = false, want true")
	}
	if cfg.TrashRetention.String() != "24h0m0s" {
		t.Fatalf("TrashRetention = %s, want 24h0m0s", cfg.TrashRetention)
	}
	if cfg.TrashPurgeInterval.String() != "5m0s" {
		t.Fatalf("TrashPurgeInterval = %s, want 5m0s", cfg.TrashPurgeInterval)
	}
	if cfg.ReconcileInterval.String() != "10m0s" {
		t.Fatalf("ReconcileInterval = %s, want 10m0s", cfg.ReconcileInterval)
	}
}

func TestLoadFromEnvRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		values map[string]string
	}{
		{
			name:   "port",
			values: map[string]string{EnvPort: "not-a-port"},
		},
		{
			name:   "public base url scheme",
			values: map[string]string{EnvPublicBaseURL: "ftp://holdfast.example"},
		},
		{
			name:   "public base url host",
			values: map[string]string{EnvPublicBaseURL: "https:///missing-host"},
		},
		{
			name:   "trash retention duration",
			values: map[string]string{EnvTrashRetention: "not-a-duration"},
		},
		{
			name:   "trash purge interval negative",
			values: map[string]string{EnvTrashPurgeInterval: "-1s"},
		},
		{
			name:   "reconcile interval invalid",
			values: map[string]string{EnvReconcileInterval: "often"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadFromEnv(func(key string) (string, bool) {
				value, ok := tt.values[key]
				return value, ok
			})
			if err == nil {
				t.Fatal("LoadFromEnv() error = nil, want error")
			}
		})
	}
}
