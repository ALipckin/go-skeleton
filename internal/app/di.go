package app

import (
	"log/slog"
	"os"

	"backend/internal/config"
)

type diContainer struct {
	cfg *config.Config
}

func newDIContainer() *diContainer {
	return &diContainer{}
}

func (d *diContainer) Config() *config.Config {
	if d.cfg == nil {
		cfg, err := config.AppConfig()
		if err != nil {
			slog.Error("failed to load configuration", "err", err)
			os.Exit(1)
		}

		d.cfg = cfg
	}

	return d.cfg
}
