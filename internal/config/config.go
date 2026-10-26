package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppPort         string
	DSN             string
	AuthBearerToken string
	MigrationsPath  string
	RedisAddr       string
}

func AppConfig() (*Config, error) {
	cfg := &Config{
		AppPort: getEnv("APP_PORT", "8080"),
		DSN: GetDSN(
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_HOST"),
			os.Getenv("DB_PORT"),
			os.Getenv("DB_DATABASE"),
		),
		AuthBearerToken: os.Getenv("AUTH_BEARER_TOKEN"),
		RedisAddr:       fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
	}

	if cfg.AuthBearerToken == "" {
		return nil, fmt.Errorf("AUTH_BEARER_TOKEN is required")
	}

	return cfg, nil
}

func GetDSN(user, password, host, port, dbname string) string {
	return fmt.Sprintf(
		`postgres://%s:%s@%s:%s/%s?sslmode=disable`,
		user,
		password,
		host,
		port,
		dbname,
	)
}

func getEnv(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
