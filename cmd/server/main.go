package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/dv1x3r/amazing-core/data"
	"github.com/dv1x3r/amazing-core/internal/api"
	"github.com/dv1x3r/amazing-core/internal/api/routes"
	"github.com/dv1x3r/amazing-core/internal/config"
	"github.com/dv1x3r/amazing-core/internal/game"
	"github.com/dv1x3r/amazing-core/internal/lib/db"
	"github.com/dv1x3r/amazing-core/internal/lib/downloader"
	"github.com/dv1x3r/amazing-core/internal/lib/logger"
	"github.com/dv1x3r/amazing-core/internal/lib/python"
	"github.com/dv1x3r/amazing-core/internal/lib/slogbus"
	"github.com/dv1x3r/amazing-core/internal/lib/webauth"

	apiservices "github.com/dv1x3r/amazing-core/internal/api/services"
	gameservices "github.com/dv1x3r/amazing-core/internal/game/services"

	"github.com/dv1x3r/w2go/w2db"
	"github.com/huandu/go-sqlbuilder"
)

var (
	version = "dev"
)

const AMAZING_CORE = `
           ___   __  ______ ____  _____  _______
          / _ | /  |/  / _ /_  / /  _/ |/ / ___/
         / __ |/ /|_/ / __ |/ /__/ //    / (_ / 
        /_/ |_/_/  /_/_/ |_/___/___/_/|_/\___/  
                        / ___/ __ \/ _ \/ __/   
                       / /__/ /_/ / , _/ _/     
                       \___/\____/_/|_/___/     
  Amazing Core %s - https://amazingcore.org/
`

func main() {
	config.SetVersion(version)
	cfg := config.Get()

	// ── Logger ──────────────────────────────────────────────────────────────────
	switch cfg.Logger.Level {
	case "debug+sql":
		logger.SetLevel(slog.LevelDebug)
	case "debug":
		logger.SetLevel(slog.LevelDebug)
	case "info":
		logger.SetLevel(slog.LevelInfo)
	case "error":
		logger.SetLevel(slog.LevelError)
	case "warn":
		logger.SetLevel(slog.LevelWarn)
	default:
		logger.SetLevel(slog.LevelDebug)
	}

	switch cfg.Logger.Handler {
	case "text":
		logger.Create(logger.TextHandler)
	case "json":
		logger.Create(logger.JsonHandler)
	case "pretty":
		logger.Create(logger.PrettyHandler)
		logger.Get().Info(fmt.Sprintf(AMAZING_CORE, version), "config", cfg)
	default:
		logger.Create(logger.PrettyHandler)
		logger.Get().Info(fmt.Sprintf(AMAZING_CORE, version), "config", cfg)
	}

	w2db.SetFlavor(sqlbuilder.SQLite)
	if cfg.Logger.Level == "debug+sql" {
		w2db.SetLogger(logger.Get())
	}

	if err := run(cfg); err != nil {
		logger.Get().Error("unable to run the server", "err", err)
		fmt.Scanln()
		os.Exit(1)
	}
}

func run(cfg config.Config) error {
	// ── Config check ────────────────────────────────────────────────────────────
	if cfg.Servers.API == "" && cfg.Servers.Game == "" && cfg.Servers.GameWS == "" {
		return errors.New("missing server configuration: no address for api, game or gameWS")
	}

	if cfg.Storage.Databases.Core == "" || cfg.Storage.Databases.Blob == "" {
		return fmt.Errorf("missing database configuration: core %q, blob %q", cfg.Storage.Databases.Core, cfg.Storage.Databases.Blob)
	}

	// ── Database folders ────────────────────────────────────────────────────────
	if err := os.MkdirAll(filepath.Dir(cfg.Storage.Databases.Core), os.ModePerm); err != nil {
		return fmt.Errorf("unable to access the folder for the core database: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.Storage.Databases.Blob), os.ModePerm); err != nil {
		return fmt.Errorf("unable to access the folder for the blob database: %w", err)
	}

	// ── Download blob.db ────────────────────────────────────────────────────────
	if cfg.Storage.Blob.Download {
		if err := downloader.DownloadIfNotExists(logger.Get(), cfg.Storage.Databases.Blob, cfg.Storage.Blob.URL); err != nil {
			return fmt.Errorf("unable to download blob.db: %w", err)
		}
	}

	// ── Blob database schema ────────────────────────────────────────────────────
	blobStore := db.NewSQLiteStore(logger.Get(), cfg.Storage.Databases.Blob)
	if err := blobStore.Open(); err != nil {
		return fmt.Errorf("unable to connect to blob.db: %w", err)
	}
	defer blobStore.Close()

	if err := blobStore.MigrateFile(data.FS, "sql/blob_db/base.sql"); err != nil {
		return fmt.Errorf("unable to initialize blob.db: %w", err)
	}

	// The core store attaches blob.db below.
	if err := blobStore.Close(); err != nil {
		return fmt.Errorf("unable to close blob.db: %w", err)
	}

	// ── Database store ──────────────────────────────────────────────────────────
	store := db.NewSQLiteStore(logger.Get(), cfg.Storage.Databases.Core, db.WithAttach("blob", cfg.Storage.Databases.Blob))
	if err := store.Open(); err != nil {
		return fmt.Errorf("unable to connect to core.db: %w", err)
	}
	defer store.Close()

	// ── Database migrations ─────────────────────────────────────────────────────
	if err := store.MigrateFile(data.FS, "sql/core_db/base.sql"); err != nil {
		return fmt.Errorf("unable to initialize core.db: %w", err)
	}

	if err := store.MigrateUp(data.FS, "sql/core_db/updates"); err != nil {
		return fmt.Errorf("unable to apply core.db updates: %w", err)
	}

	// ── Services & Servers ──────────────────────────────────────────────────────
	logBus := slogbus.New()

	gameLogger := slog.New(logBus.Handler(logger.Get().Handler()))
	gameSvc := gameservices.NewService(store)
	gameServer := game.NewServer(gameLogger, cfg, gameSvc)

	apiAuthenticator := webauth.NewAuthenticator(cfg.Secure.Session.Secure, cfg.Secure.Session.Key, cfg.Secure.Auth.Username, cfg.Secure.Auth.Password)
	apiSvc := apiservices.NewService(logger.Get(), store, cfg, python.NewRunner(logger.Get(), cfg.Python.Venv))
	apiServer := api.NewServer(logger.Get(), routes.NewHandler(apiSvc, apiAuthenticator, logBus), store)

	interruptCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 3)
	if cfg.Servers.API != "" {
		go func() { serveErr <- apiServer.ListenAndServe(cfg.Servers.API) }()
	}
	if cfg.Servers.Game != "" {
		go func() { serveErr <- gameServer.ListenAndServe(cfg.Servers.Game) }()
	}
	if cfg.Servers.GameWS != "" {
		go func() { serveErr <- gameServer.ListenAndServeWS(cfg.Servers.GameWS) }()
	}

	var err error
	select {
	case <-interruptCtx.Done():
	case err = <-serveErr:
	}

	// Wait for interrupt signal to gracefully shut down the server with a timeout of 10 seconds.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logBus.Close() // end log watch streams

	// At the same time, so a long download from the api does not take the time of the players.
	var wg sync.WaitGroup
	wg.Go(func() { apiServer.Shutdown(shutdownCtx) })
	wg.Go(func() { gameServer.Shutdown(shutdownCtx) })
	wg.Wait()
	return err
}
