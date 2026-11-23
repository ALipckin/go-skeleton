package repository

import "log/slog"

type NotificationDB interface {
	Query(query string) error
	Exec(query string) error
	BulkInsert(query string, args ...any) error
}

type NotificationRepo interface{}

type notificationRepo struct {
	db NotificationDB
}

func NewNotificationRepo(db NotificationDB) NotificationRepo {
	slog.Info("notification repository created")
	return &notificationRepo{db: db}
}
