package repository

import "log/slog"

type UserDB interface {
	Query(query string) error
	QueryRow(query string) error
	Exec(query string) error
}

type UserRepo interface{}

type userRepo struct {
	db UserDB
}

func NewUserRepo(db UserDB) UserRepo {
	slog.Info("user repository created")
	return &userRepo{db: db}
}
