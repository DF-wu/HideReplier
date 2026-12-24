package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DF-wu/HideReplier/internal/app"
	"github.com/DF-wu/HideReplier/internal/config"
	"github.com/DF-wu/HideReplier/internal/service"
	"github.com/DF-wu/HideReplier/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	mongoStore, err := store.NewMongoStore(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to mongodb: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if closeErr := mongoStore.Close(shutdownCtx); closeErr != nil {
			log.Printf("failed to close mongodb client: %v", closeErr)
		}
	}()

	discordService := service.NewDiscordService(cfg, mongoStore)

	handler, err := app.NewHandler(cfg, discordService, os.DirFS(cfg.StaticDir))
	if err != nil {
		return fmt.Errorf("failed to initialize app (STATIC_DIR=%s): %w", cfg.StaticDir, err)
	}

	server := &http.Server{
		Addr:              cfg.ListenAddress(),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	log.Printf("HideReplier Go server listening on %s", cfg.ListenAddress())
	return serve(ctx, server)
}

// ListenAndServe returns when the listener closes, before active handlers
// finish. Wait for Shutdown here so run keeps MongoDB open during the drain.
func serve(ctx context.Context, server *http.Server) error {
	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()

	select {
	case err := <-stopped:
		return fmt.Errorf("http server failed: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("http shutdown: %w", err)
		}
		return nil
	}
}
