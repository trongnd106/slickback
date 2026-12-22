// Package logger wires log4go from `log4go.json` so service log lines are
// routed by the JSON configuration (console + rotating files).
package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	log "github.com/jeanphorn/log4go"

	"bsmart/service/internal/config"
)

// Load configures log4go from the configured log4go.json. It is optional: when
// the file is missing the package keeps log4go's default console logger.
func Load() {
	path := config.ResolvePath(config.Get().LogConfigFile)
	ensureLogDir(path)
	if _, err := os.Stat(path); err != nil {
		return
	}
	log.LoadConfiguration(path)
}

// ensureLogDir creates the directory of each configured log file so log4go's
// FileLogWriter can open it (the library does not create parent directories).
func ensureLogDir(configPath string) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return
	}
	var raw struct {
		Files []struct {
			Filename string `json:"filename"`
		} `json:"files"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return
	}
	for _, f := range raw.Files {
		if f.Filename == "" {
			continue
		}
		dir := filepath.Dir(config.ResolvePath(f.Filename))
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				fmt.Fprintf(os.Stderr, "logger: cannot create log dir %s: %v\n", dir, err)
			}
		}
	}
}

// Close flushes the log writers.
func Close() { log.Close() }

// Info logs an informational message.
func Info(format string, args ...interface{}) { log.Info(format, args...) }

// Debug logs a debug message.
func Debug(format string, args ...interface{}) { log.Debug(format, args...) }

// Warn logs a warning message.
func Warn(format string, args ...interface{}) { _ = log.Warn(format, args...) }

// Error logs an error message.
func Error(format string, args ...interface{}) { _ = log.Error(format, args...) }

// Fatal logs a critical message and exits with status 1.
func Fatal(format string, args ...interface{}) {
	_ = log.Critical(format, args...)
	Close()
	os.Exit(1)
}
