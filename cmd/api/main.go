package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"renderer/internal/config"
	"renderer/internal/httpapi"
	"renderer/internal/metrics"
	"renderer/internal/render"
	"renderer/internal/security"
)

func main() {
	cfg := config.Load()
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)

	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mgr, err := render.NewBrowserManager(rootCtx, cfg)
	if err != nil {
		logger.Fatalf("failed to start browser manager: %v", err)
	}
	defer mgr.Close()

	guard := security.NewURLGuard(cfg.BlockPrivateNetworks)
	m := metrics.NewCollector()

	srv := &http.Server{
		Addr:              cfg.Address(),
		Handler:           httpapi.NewServer(cfg, mgr, guard, m, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Printf("api listening on %s", cfg.Address())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-rootCtx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("graceful shutdown failed: %v", err)
	}
}
