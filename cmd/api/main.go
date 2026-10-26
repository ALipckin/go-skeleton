package main

import (
	"backend/internal/app"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/http/router"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	a := app.New()

	if err := a.Run(); err != nil {
		slog.Error("application error", "err", err)
		os.Exit(1)
	}

	cfg, err := config.AppConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("init database: %v", err)
	}
	defer db.Close()

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router.New(cfg.AuthBearerToken),
	}

	log.Printf("server started on :%s", cfg.AppPort)
	if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("run http server: %v", err)
	}
}
