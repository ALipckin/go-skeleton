package service

import "log/slog"

type UserRepository interface {
}

type UserAuthService interface {
	ValidateToken(token string) bool
}

type UserService interface {
	GetProfile(token string) string
}

type userService struct {
	userRepo    UserRepository
	authService UserAuthService
}

func NewUserService(userRepo UserRepository, authService UserAuthService) UserService {
	slog.Info("user service created")
	return &userService{
		userRepo:    userRepo,
		authService: authService,
	}
}

func (s *userService) GetProfile(token string) string {
	if !s.authService.ValidateToken(token) {
		return "unauthorized"
	}

	return "user profile data"
}
