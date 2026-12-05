package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"backend/internal/api"
	"backend/internal/config"
	"backend/internal/database"
)

func Run(ctx context.Context, cfg *config.Config) error {
	db, err := database.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("initialize PostgreSQL: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("close PostgreSQL", "err", err)
		}
	}()

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", ":"+cfg.AppPort)
	if err != nil {
		return fmt.Errorf("listen for HTTP: %w", err)
	}

	server := &http.Server{
		Handler:           api.NewHandler(cfg.AuthBearerToken),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("server started", "addr", listener.Addr())

	return serve(ctx, server, listener)
}

func serve(ctx context.Context, server *http.Server, listener net.Listener) error {
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()

	var serveErr error
	select {
	case serveErr = <-done:
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return errors.Join(fmt.Errorf("shut down HTTP server: %w", err), server.Close())
		}
		serveErr = <-done
	}

	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", serveErr)
	}
	return nil
}
