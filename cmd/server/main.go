package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"petalstudio/internal/auth"
	"petalstudio/internal/config"
	"petalstudio/internal/db"
	"petalstudio/internal/handlers"
	"petalstudio/internal/payments"
)

func main() {
	cfg := config.Load()
	initLogger(cfg)

	gdb, err := db.Connect(cfg)
	if err != nil {
		slog.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	if err := db.Migrate(gdb); err != nil {
		slog.Error("database migration failed", "err", err)
		os.Exit(1)
	}

	sm := auth.NewSessionManager(cfg)
	oauthClient := auth.NewGitHubProvider(cfg)
	pay := payments.New(cfg)

	srv := handlers.New(cfg, gdb, sm, oauthClient, pay)

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("server listening",
			"addr", cfg.Addr,
			"env", cfg.Env,
			"oauth", oauthClient.Enabled(),
			"stripe", pay.Enabled(),
		)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown", "err", err)
	}
	srv.Hub().Close()
	slog.Info("bye")
}

func initLogger(cfg config.Config) {
	level := slog.LevelInfo
	if cfg.Env == "development" {
		level = slog.LevelDebug
	}
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	if cfg.IsProd() {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	}
	slog.SetDefault(slog.New(handler))
}
