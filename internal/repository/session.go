package repository

import "log/slog"

type SessionDB interface {
	Query(query string) error
	Exec(query string) error
	BeginTx() error
}

type SessionCache interface {
	Get(key string) (string, error)
	Set(key, value string) error
}

type SessionRepo interface{}

type sessionRepo struct {
	db    SessionDB
	cache SessionCache
}

func NewSessionRepo(db SessionDB, cache SessionCache) SessionRepo {
	slog.Info("session repository created")
	return &sessionRepo{db: db, cache: cache}
}
