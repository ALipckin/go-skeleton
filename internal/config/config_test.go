package config

import (
	"net/url"
	"strings"
	"testing"
)

func TestAppConfig(t *testing.T) {
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_USER", "user@example")
	t.Setenv("DB_PASSWORD", "p:/?#@% word")
	t.Setenv("DB_DATABASE", "db/name")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("AUTH_BEARER_TOKEN", "test-token")
	t.Setenv("MIGRATIONS_PATH", "file:///workspace/migrations")

	cfg, err := AppConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppPort != "8080" || cfg.MigrationsPath != "file:///workspace/migrations" {
		t.Fatalf("unexpected app port %q or migrations path %q", cfg.AppPort, cfg.MigrationsPath)
	}
	dsn, err := url.Parse(cfg.DSN)
	if err != nil {
		t.Fatal("invalid PostgreSQL DSN")
	}
	password, _ := dsn.User.Password()
	if dsn.Host != "db:5432" || dsn.User.Username() != "user@example" ||
		password != "p:/?#@% word" || dsn.Path != "/db/name" {
		t.Fatal("PostgreSQL connection settings changed while encoding the DSN")
	}

	t.Setenv("MIGRATIONS_PATH", "")
	cfg, err = AppConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MigrationsPath != "file://internal/database/migrations" {
		t.Fatalf("unexpected default migrations path %q", cfg.MigrationsPath)
	}

	for _, key := range []string{"DB_USER", "DB_PASSWORD", "DB_DATABASE", "AUTH_BEARER_TOKEN"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "")
			if _, err := AppConfig(); err == nil || !strings.Contains(err.Error(), key) {
				t.Fatalf("missing %s returned error %v", key, err)
			}
		})
	}

	t.Run("invalid database port", func(t *testing.T) {
		t.Setenv("DB_PORT", "invalid")
		if _, err := AppConfig(); err == nil || !strings.Contains(err.Error(), "DB_PORT") {
			t.Fatalf("invalid DB_PORT returned error %v", err)
		}
	})
}
