package main

import (
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/http/router"
	"log"
	"net/http"
)

func main() {
	cfg, err := config.Load()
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
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("run http server: %v", err)
	}
}
