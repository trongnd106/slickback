// Command server runs the BSmart deterministic worksheet engine (Go, no LLM).
package main

import (
	"errors"
	"net/http"
	"strconv"

	"bsmart/service/internal/config"
	"bsmart/service/internal/logger"
	"bsmart/service/internal/server"
	"bsmart/service/internal/storage"
)

func main() {
	if err := config.Load(); err != nil {
		panic("cannot read conf.json: " + err.Error())
	}
	logger.Load()
	defer logger.Close()

	cfg := config.Get()
	store := storage.New(config.ResolvePath(cfg.StorageDir))
	if err := store.EnsureDirs(); err != nil {
		logger.Warn("cannot create storage dir %s: %v", store.WorksheetsDir(), err)
	}
	addr := cfg.Host + ":" + strconv.Itoa(cfg.Port)
	logger.Info("bsmart-service listening on http://%s (storage %s)", addr, store.Root())
	srv := server.New(store)
	if err := srv.ListenAndServe(cfg.Host, strconv.Itoa(cfg.Port), cfg.CORSOrigins); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("server error: %v", err)
	}
}
