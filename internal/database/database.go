package database

import "log/slog"

type DB interface {
	Query(query string) error
	QueryRow(query string) error
	Exec(query string) error
	BeginTx() error
	BulkInsert(query string, args ...any) error
	Close() error
}

type postgresDB struct {
	dsn string
}

func New(dsn string) (DB, error) {
	slog.Info("connected to database")
	return &postgresDB{dsn: dsn}, nil
}

func (db *postgresDB) Query(query string) error {
	return nil
}

func (db *postgresDB) QueryRow(query string) error {
	return nil
}

func (db *postgresDB) Exec(query string) error {
	return nil
}

func (db *postgresDB) BeginTx() error {
	return nil
}

func (db *postgresDB) BulkInsert(query string, args ...any) error {
	return nil
}

func (db *postgresDB) Close() error {
	slog.Info("database connection closed")
	return nil
}
