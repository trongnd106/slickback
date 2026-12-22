// Package config loads the service configuration from `conf.json` (next to
// the working directory, the executable, or the path given in SERVICE_CONFIG).
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config is the JSON configuration file (`conf.json`) shape.
type Config struct {
	Host          string   `json:"host"`
	Port          int      `json:"port"`
	StorageDir    string   `json:"storage_dir"`
	CORSOrigins   []string `json:"cors_origins"`
	LogConfigFile string   `json:"log_config"`
}

// configDir is the directory the loaded conf.json came from ("" if none).
// Relative paths in the file resolve against it so the server works from any
// current working directory.
var configDir string

// loaded holds the active configuration (defaults when no file was found).
var loaded = defaults()

func defaults() Config {
	return Config{
		Host:          "127.0.0.1",
		Port:          8001,
		StorageDir:    "storage",
		CORSOrigins:   []string{"*"},
		LogConfigFile: "log4go.json",
	}
}

// Load reads conf.json. Search order: $SERVICE_CONFIG, ./conf.json,
// <exe dir>/conf.json. A missing file keeps the defaults; a malformed file is
// returned as an error so startup fails loudly.
func Load() error {
	candidates := make([]string, 0, 3)
	if p := strings.TrimSpace(os.Getenv("SERVICE_CONFIG")); p != "" {
		candidates = append(candidates, p)
	}
	candidates = append(candidates, "conf.json")
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "conf.json"))
	}
	for _, path := range candidates {
		abs, err := filepath.Abs(path)
		if err != nil {
			continue
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			continue
		}
		cfg := defaults()
		if err := json.Unmarshal(data, &cfg); err != nil {
			return err
		}
		loaded = cfg.normalized()
		configDir = filepath.Dir(abs)
		return nil
	}
	loaded = loaded.normalized()
	return nil
}

func (c Config) normalized() Config {
	if strings.TrimSpace(c.Host) == "" {
		c.Host = defaults().Host
	}
	if c.Port <= 0 || c.Port > 65535 {
		c.Port = defaults().Port
	}
	if strings.TrimSpace(c.StorageDir) == "" {
		c.StorageDir = defaults().StorageDir
	}
	cleaned := make([]string, 0, len(c.CORSOrigins))
	for _, o := range c.CORSOrigins {
		if v := strings.TrimSpace(o); v != "" {
			cleaned = append(cleaned, v)
		}
	}
	if len(cleaned) == 0 {
		cleaned = defaults().CORSOrigins
	}
	c.CORSOrigins = cleaned
	if strings.TrimSpace(c.LogConfigFile) == "" {
		c.LogConfigFile = defaults().LogConfigFile
	}
	return c
}

// Get returns the active configuration.
func Get() Config { return loaded }

// ResolvePath turns a relative path from conf.json into an absolute one
// anchored at the conf.json directory (falling back to the working directory).
func ResolvePath(p string) string {
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	base := configDir
	if base == "" {
		wd, err := os.Getwd()
		if err != nil {
			return p
		}
		base = wd
	}
	return filepath.Clean(filepath.Join(base, p))
}
