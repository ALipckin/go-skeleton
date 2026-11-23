package app

import (
	"log/slog"
	"os"

	"backend/internal/api"
	"backend/internal/cache"
	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/events"
	"backend/internal/repository"
	"backend/internal/service"
)

type diContainer struct {
	cfg *config.Config

	db       database.DB
	cache    cache.Cache
	eventBus events.EventBus

	userRepo         repository.UserRepo
	sessionRepo      repository.SessionRepo
	notificationRepo repository.NotificationRepo

	authService         service.AuthService
	userService         service.UserService
	notificationService service.NotificationService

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

func (d *diContainer) EventBus() events.EventBus {
	if d.eventBus == nil {
		d.eventBus = events.NewEventBus()
	}

	return d.eventBus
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

func (d *diContainer) NotificationRepo() repository.NotificationRepo {
	if d.notificationRepo == nil {
		d.notificationRepo = repository.NewNotificationRepo(d.DB())
	}

	return d.notificationRepo
}

func (d *diContainer) AuthService() service.AuthService {
	if d.authService == nil {
		d.authService = service.NewAuthService(d.UserRepo(), d.SessionRepo(), d.Cache(), d.EventBus())
	}

	return d.authService
}

func (d *diContainer) UserService() service.UserService {
	if d.userService == nil {
		d.userService = service.NewUserService(d.UserRepo(), d.AuthService(), d.EventBus())
	}

	return d.userService
}

func (d *diContainer) NotificationService() service.NotificationService {
	if d.notificationService == nil {
		d.notificationService = service.NewNotificationService(d.NotificationRepo(), d.UserService(), d.EventBus())
	}

	return d.notificationService
}

func (d *diContainer) Handler() api.Handler {
	if d.handler == nil {
		d.handler = api.NewHandler(
			d.UserService(),
			d.AuthService(),
			d.NotificationService(),
		)
	}

	return d.handler
}
