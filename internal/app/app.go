package app

import (
	"log/slog"
	"net/http"

	"backend/internal/api"
)

type App struct {
	diContainer *diContainer
	httpServer  *http.Server
}

func New() *App {
	a := &App{
		diContainer: newDIContainer(),
	}

	a.initDeps()

	return a
}

func (a *App) initDeps() {
	inits := []func(){
		a.initHTTPServer,
	}

	for _, fn := range inits {
		fn()
	}
}

func (a *App) initHTTPServer() {
	cfg := a.diContainer.Config()
	a.httpServer = &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: api.NewHandler(cfg.AuthBearerToken),
	}
}

func (a *App) Run() error {
	slog.Info("server started", "addr", a.httpServer.Addr)

	return a.httpServer.ListenAndServe()
}
