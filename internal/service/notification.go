package service

import "log/slog"

type NotificationRepository interface {
}

type NotificationUserService interface {
}

type NotificationEventSubscriber interface {
	Subscribe(event string, handler func())
}

type NotificationService interface{}

type notificationService struct {
	notificationRepo NotificationRepository
	userService      NotificationUserService
	events           NotificationEventSubscriber
}

func NewNotificationService(
	notificationRepo NotificationRepository,
	userService NotificationUserService,
	events NotificationEventSubscriber,
) NotificationService {
	slog.Info("notification service created")
	return &notificationService{
		notificationRepo: notificationRepo,
		userService:      userService,
		events:           events,
	}
}
