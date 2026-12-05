package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"backend/internal/app"
	"backend/internal/config"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Restore the default signal action after the first shutdown request.
	stopWatching := context.AfterFunc(ctx, stop)
	defer stopWatching()

	cfg, err := config.AppConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	return app.Run(ctx, cfg)
}
