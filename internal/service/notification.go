package service

import "log/slog"

type NotificationRepository interface {
	// методы, которые NotificationService использует из репозитория уведомлений
}

type NotificationUserService interface {
	// методы, которые NotificationService использует из сервиса пользователей
}

type NotificationEventSubscriber interface {
	Subscribe(event string, handler func())
}

type NotificationService interface{}

// notificationService — сервис уведомлений.
type notificationService struct {
	notificationRepo NotificationRepository
	userService      NotificationUserService
	events           NotificationEventSubscriber
}

// NewNotificationService создаёт сервис уведомлений.
func NewNotificationService(
	notificationRepo NotificationRepository,
	userService NotificationUserService,
	events NotificationEventSubscriber,
) NotificationService {
	slog.Info("сервис уведомлений создан")
	return &notificationService{
		notificationRepo: notificationRepo,
		userService:      userService,
		events:           events,
	}
}
