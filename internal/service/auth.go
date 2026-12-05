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

type AuthService interface {
	ValidateToken(token string) bool
}

type authService struct {
	userRepo    AuthUserRepository
	sessionRepo AuthSessionRepository
	cache       AuthCache
}

func NewAuthService(
	userRepo AuthUserRepository,
	sessionRepo AuthSessionRepository,
	cache AuthCache,
) AuthService {
	slog.Info("authentication service created")
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		cache:       cache,
	}
}

func (s *authService) ValidateToken(token string) bool {
	slog.Info("validating token", "token", token)

	_, err := s.cache.Get(token)

	return err == nil
}
