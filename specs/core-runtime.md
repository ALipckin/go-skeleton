# Core runtime consolidation

## Requirements and acceptance criteria

- Route assembly has no Notification or event bus dependencies. Health and User profile behavior remain reachable during the wiring change.
- `GET /health` stays public. `GET /v1/ping` and `GET /users/me` use the configured `AUTH_BEARER_TOKEN`. Missing, malformed, or rejected credentials receive JSON HTTP 401. Authorized responses retain the documented ping and existing profile payloads. The profile remains placeholder data.
- The executable loads configuration once, opens PostgreSQL and applies migrations before serving, then owns a single listener through shutdown. Configuration, connection, migration, and listener failures produce a process error. An interrupt or termination signal drains the HTTP server and releases the database.
- The Compose migration URL is honored. An unset migration URL defaults to the repository migration directory. The supplied PostgreSQL credentials are passed intact.

## Implementation plan

1. Add a route regression test. Remove the dormant Notification constructor chain and inert event bus wiring. Verify the routes and commit the cleanup.
2. Add HTTP cases for both protected routes and malformed or missing credentials. Reuse Bearer middleware in the serving route assembly, remove the cache-backed placeholder credential path, and commit authentication independently.
3. Test effective migration configuration and server lifecycle. Consolidate process startup, reconnect to the PostgreSQL migration path, and remove the duplicate router. Verify source checks and exercise startup, migrations, requests, restart, and shutdown using a temporary PostgreSQL database before committing.
