package app

import (
	"log/slog"
	"os"

	"backend/internal/api"
	"backend/internal/cache"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/repository"
	"backend/internal/service"
)

type diContainer struct {
	cfg *config.Config

	db    database.DB
	cache cache.Cache

	userRepo    repository.UserRepo
	sessionRepo repository.SessionRepo

	authService service.AuthService
	userService service.UserService

	handler api.Handler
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

func (d *diContainer) DB() database.DB {
	if d.db == nil {
		db, err := database.New(d.Config().DSN)
		if err != nil {
			slog.Error("failed to connect to database", "err", err)
			os.Exit(1)
		}

		d.db = db
	}

	return d.db
}

func (d *diContainer) Cache() cache.Cache {
	if d.cache == nil {
		d.cache = cache.New(d.Config().RedisAddr)
	}

	return d.cache
}

func (d *diContainer) UserRepo() repository.UserRepo {
	if d.userRepo == nil {
		d.userRepo = repository.NewUserRepo(d.DB())
	}

	return d.userRepo
}

func (d *diContainer) SessionRepo() repository.SessionRepo {
	if d.sessionRepo == nil {
		d.sessionRepo = repository.NewSessionRepo(d.DB(), d.Cache())
	}

	return d.sessionRepo
}

func (d *diContainer) AuthService() service.AuthService {
	if d.authService == nil {
		d.authService = service.NewAuthService(d.UserRepo(), d.SessionRepo(), d.Cache())
	}

	return d.authService
}

func (d *diContainer) UserService() service.UserService {
	if d.userService == nil {
		d.userService = service.NewUserService(d.UserRepo(), d.AuthService())
	}

	return d.userService
}

func (d *diContainer) Handler() api.Handler {
	if d.handler == nil {
		d.handler = api.NewHandler(d.UserService())
	}

	return d.handler
}
