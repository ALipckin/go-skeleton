package service

import "log/slog"

type AuthUserRepository interface {
}

type AuthSessionRepository interface {
}

type AuthCache interface {
	Get(key string) (string, error)
	Set(key, value string) error
}

type AuthEventPublisher interface {
	Publish(event string)
}

type AuthService interface {
	ValidateToken(token string) bool
}

type authService struct {
	userRepo    AuthUserRepository
	sessionRepo AuthSessionRepository
	cache       AuthCache
	events      AuthEventPublisher
}

func NewAuthService(
	userRepo AuthUserRepository,
	sessionRepo AuthSessionRepository,
	cache AuthCache,
	events AuthEventPublisher,
) AuthService {
	slog.Info("authentication service created")
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		cache:       cache,
		events:      events,
	}
}

func (s *authService) ValidateToken(token string) bool {
	slog.Info("validating token", "token", token)

	_, err := s.cache.Get(token)

	return err == nil
}
