# Go Skeleton

Minimal Go REST service skeleton with Docker Compose (app + PostgreSQL), migrations, auth middleware, and a couple of endpoints.

## Stack

- Go 1.27
- PostgreSQL 17
- Docker Compose

## Run

```bash
cp .env.example .env
make docker-up
```

API is available at `http://localhost:${APP_PORT}`.

## Endpoints

- `GET /health` - public health check (`200 ok`)
- `GET /v1/ping` - protected ping (`200 pong`)
- `GET /users/me` - protected profile placeholder (`200 user profile data`)

Example:

```bash
curl -i http://localhost:8080/health
curl -i -H 'Authorization: Bearer dev-token' http://localhost:8080/v1/ping
```

## Config

Configuration is read from environment variables (see `.env.example`).

Required:

- `DB_USER`, `DB_PASSWORD`, `DB_DATABASE`
- `AUTH_BEARER_TOKEN`

The app connects to PostgreSQL and applies migrations before serving HTTP.
`MIGRATIONS_PATH` defaults to `file://internal/database/migrations` and
Docker Compose supplies an absolute path.

## Tests

Run tests inside Docker:

```bash
make test
```

## Useful commands

```bash
make lint
make build
make docker-up-prod
make docker-down-prod
make docker-logs
make docker-down
make docker-clean
```
