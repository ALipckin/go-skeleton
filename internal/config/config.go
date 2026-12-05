package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
)

type Config struct {
	AppPort         string
	DSN             string
	AuthBearerToken string
	MigrationsPath  string
}

func AppConfig() (*Config, error) {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_DATABASE")
	token := os.Getenv("AUTH_BEARER_TOKEN")
	if user == "" || password == "" || dbName == "" {
		return nil, errors.New("DB_USER, DB_PASSWORD, and DB_DATABASE are required")
	}
	if token == "" {
		return nil, errors.New("AUTH_BEARER_TOKEN is required")
	}

	dbPort := getEnv("DB_PORT", "5432")
	port, err := strconv.Atoi(dbPort)
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("DB_PORT must be between 1 and 65535")
	}

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(getEnv("DB_HOST", "db"), strconv.Itoa(port)),
		Path:     "/" + dbName,
		RawPath:  "/" + url.PathEscape(dbName),
		RawQuery: "sslmode=disable",
	}
	dsnString := dsn.String()
	if _, err := url.Parse(dsnString); err != nil {
		return nil, errors.New("DB_HOST is invalid")
	}
	return &Config{
		AppPort:         getEnv("APP_PORT", "8080"),
		DSN:             dsnString,
		AuthBearerToken: token,
		MigrationsPath:  getEnv("MIGRATIONS_PATH", "file://internal/database/migrations"),
	}, nil
}

func getEnv(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
