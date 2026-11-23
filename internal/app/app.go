package app

import (
	"log/slog"
	"net/http"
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
	a.httpServer = &http.Server{
		Addr:    ":" + a.diContainer.Config().AppPort,
		Handler: a.diContainer.Handler().Routes(),
	}
}

func (a *App) Run() error {
	slog.Info("server started", "addr", a.httpServer.Addr)

	return a.httpServer.ListenAndServe()
}
