package database

import "log/slog"

// DB — интерфейс подключения к базе данных.
// Объединяет все методы, которые нужны репозиториям.
// Структура неэкспортируемая - создать объект можно только через New.
type DB interface {
	Query(query string) error
	QueryRow(query string) error
	Exec(query string) error
	BeginTx() error
	BulkInsert(query string, args ...any) error
	Close() error
}

// postgresDB — обёртка над подключением к базе данных.
type postgresDB struct {
	dsn string
}

// New создаёт подключение к базе данных.
func New(dsn string) (DB, error) {
	slog.Info("подключились к БД")
	return &postgresDB{dsn: dsn}, nil
}

// Query выполняет запрос, возвращающий несколько строк.
func (db *postgresDB) Query(query string) error {
	return nil
}

// QueryRow выполняет запрос, возвращающий одну строку.
func (db *postgresDB) QueryRow(query string) error {
	return nil
}

// Exec выполняет запрос без возврата строк.
func (db *postgresDB) Exec(query string) error {
	return nil
}

// BeginTx начинает транзакцию.
func (db *postgresDB) BeginTx() error {
	return nil
}

// BulkInsert выполняет массовую вставку.
func (db *postgresDB) BulkInsert(query string, args ...any) error {
	return nil
}

// Close закрывает подключение к базе данных.
func (db *postgresDB) Close() error {
	slog.Info("подключение к БД закрыто")
	return nil
}
