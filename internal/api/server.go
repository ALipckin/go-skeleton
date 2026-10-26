package api

import (
	"fmt"
	"log/slog"
	"net/http"
)

type UserService interface {
	GetProfile(token string) string
}

type AuthService interface {
	// методы, которые хендлер использует из сервиса авторизации
}

type NotificationService interface {
	// методы, которые хендлер использует из сервиса уведомлений
}

type Handler interface {
	Routes() http.Handler
}

type handler struct {
	userService         UserService
	authService         AuthService
	notificationService NotificationService
}

func NewHandler(
	userService UserService,
	authService AuthService,
	notificationService NotificationService,
) Handler {
	return &handler{
		userService:         userService,
		authService:         authService,
		notificationService: notificationService,
	}
}

func (h *handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.healthHandler)
	mux.HandleFunc("/users/me", h.getUserProfile)

	return mux
}

func (h *handler) healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)

	if _, err := fmt.Fprintln(w, "ok"); err != nil {
		slog.Error("ошибка записи ответа", "err", err)
	}
}

func (h *handler) getUserProfile(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	profile := h.userService.GetProfile(token)

	w.WriteHeader(http.StatusOK)

	if _, err := fmt.Fprintln(w, profile); err != nil {
		slog.Error("ошибка записи ответа", "err", err)
	}
}
