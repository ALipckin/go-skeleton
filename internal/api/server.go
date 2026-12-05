package api

import (
	"io"
	"log/slog"
	"net/http"

	"backend/internal/http/middleware"
)

func NewHandler(bearerToken string) http.Handler {
	protected := middleware.BearerAuth(bearerToken)
	mux := http.NewServeMux()
	mux.Handle("GET /health", textResponse("ok\n"))
	mux.Handle("GET /v1/ping", protected(textResponse("pong")))
	mux.Handle("GET /users/me", protected(textResponse("user profile data\n")))

	return mux
}

func textResponse(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if _, err := io.WriteString(w, body); err != nil {
			slog.Error("failed to write response", "err", err)
		}
	}
}
