package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	DefaultPort    = "8080"
	DefaultDataDir = "data"
	DBFileName     = "holdfast.db"

	DefaultTrashRetention     = 30 * 24 * time.Hour
	DefaultTrashPurgeInterval = time.Hour
	DefaultReconcileInterval  = time.Hour

	EnvPort               = "HOLDFAST_PORT"
	EnvDataDir            = "HOLDFAST_DATA_DIR"
	EnvPublicBaseURL      = "HOLDFAST_PUBLIC_BASE_URL"
	EnvTrashRetention     = "HOLDFAST_TRASH_RETENTION"
	EnvTrashPurgeInterval = "HOLDFAST_TRASH_PURGE_INTERVAL"
	EnvReconcileInterval  = "HOLDFAST_RECONCILE_INTERVAL"
)

type Config struct {
	Port                    string
	DataDir                 string
	DBPath                  string
	PublicBaseURL           *url.URL
	PublicBaseURLConfigured bool
	TrashRetention          time.Duration
	TrashPurgeInterval      time.Duration
	ReconcileInterval       time.Duration
}

func Load() (Config, error) {
	return LoadFromEnv(os.LookupEnv)
}

func LoadFromEnv(lookup func(string) (string, bool)) (Config, error) {
	port := DefaultPort
	if value, ok := lookup(EnvPort); ok && value != "" {
		port = value
	}
	if err := validatePort(port); err != nil {
		return Config{}, err
	}

	dataDir := DefaultDataDir
	if value, ok := lookup(EnvDataDir); ok && value != "" {
		dataDir = value
	}
	if dataDir == "" {
		return Config{}, fmt.Errorf("%s must not be empty", EnvDataDir)
	}

	publicBaseRaw := "http://localhost:" + port
	publicBaseConfigured := false
	if value, ok := lookup(EnvPublicBaseURL); ok && value != "" {
		publicBaseRaw = value
		publicBaseConfigured = true
	}
	publicBaseURL, err := parsePublicBaseURL(publicBaseRaw)
	if err != nil {
		return Config{}, err
	}

	trashRetention := DefaultTrashRetention
	if value, ok := lookup(EnvTrashRetention); ok && value != "" {
		trashRetention, err = parseNonNegativeDuration(EnvTrashRetention, value)
		if err != nil {
			return Config{}, err
		}
	}

	trashPurgeInterval := DefaultTrashPurgeInterval
	if value, ok := lookup(EnvTrashPurgeInterval); ok && value != "" {
		trashPurgeInterval, err = parseNonNegativeDuration(EnvTrashPurgeInterval, value)
		if err != nil {
			return Config{}, err
		}
	}

	reconcileInterval := DefaultReconcileInterval
	if value, ok := lookup(EnvReconcileInterval); ok && value != "" {
		reconcileInterval, err = parseNonNegativeDuration(EnvReconcileInterval, value)
		if err != nil {
			return Config{}, err
		}
	}

	dataDir = filepath.Clean(dataDir)
	return Config{
		Port:                    port,
		DataDir:                 dataDir,
		DBPath:                  filepath.Join(dataDir, DBFileName),
		PublicBaseURL:           publicBaseURL,
		PublicBaseURLConfigured: publicBaseConfigured,
		TrashRetention:          trashRetention,
		TrashPurgeInterval:      trashPurgeInterval,
		ReconcileInterval:       reconcileInterval,
	}, nil
}

func (c Config) Addr() string {
	return ":" + c.Port
}

func validatePort(port string) error {
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return fmt.Errorf("%s must be a TCP port from 1 to 65535", EnvPort)
	}
	return nil
}

func parsePublicBaseURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s is invalid: %w", EnvPublicBaseURL, err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("%s must use http or https", EnvPublicBaseURL)
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("%s must include a host", EnvPublicBaseURL)
	}
	parsed.Path = trimTrailingSlash(parsed.Path)
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return parsed, nil
}

func parseNonNegativeDuration(name, raw string) (time.Duration, error) {
	duration, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s is invalid: %w", name, err)
	}
	if duration < 0 {
		return 0, fmt.Errorf("%s must not be negative", name)
	}
	return duration, nil
}

func trimTrailingSlash(path string) string {
	for len(path) > 1 && path[len(path)-1] == '/' {
		path = path[:len(path)-1]
	}
	return path
}
