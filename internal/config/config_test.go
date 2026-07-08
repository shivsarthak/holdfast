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
}

func TestLoadFromEnvOverrides(t *testing.T) {
	values := map[string]string{
		EnvPort:          "9090",
		EnvDataDir:       "/tmp/cloud-data",
		EnvPublicBaseURL: "https://cloud.example/base/",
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
	if cfg.DataDir != "/tmp/cloud-data" {
		t.Fatalf("DataDir = %q", cfg.DataDir)
	}
	if cfg.DBPath != filepath.Join("/tmp/cloud-data", DBFileName) {
		t.Fatalf("DBPath = %q", cfg.DBPath)
	}
	if got := cfg.PublicBaseURL.String(); got != "https://cloud.example/base" {
		t.Fatalf("PublicBaseURL = %q", got)
	}
	if !cfg.PublicBaseURLConfigured {
		t.Fatal("PublicBaseURLConfigured = false, want true")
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
			values: map[string]string{EnvPublicBaseURL: "ftp://cloud.example"},
		},
		{
			name:   "public base url host",
			values: map[string]string{EnvPublicBaseURL: "https:///missing-host"},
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
