# Linkboard

A fast, zero-framework bookmark service written in Go and backed by PostgreSQL. Built with clean layer boundaries, connection pooling, and versioned SQL migrations.

## Why It Exists

Most starter APIs hide everything behind heavy frameworks and ORMs. Linkboard uses Go's standard HTTP router and raw SQL over `pgxpool` so every request path, query, and connection lifecycle stays explicit and predictable.

## Stack

- **Runtime:** Go (`net/http`)
- **Database:** PostgreSQL 17 (`pgx/v5` connection pool)
- **Infra:** Docker Compose, multi-stage Dockerfile, GitHub Actions

## Request Flow

```text
Request ─▶ net/http Router ─▶ Handler ─▶ Service ─▶ Repository ─▶ Postgres
```

- **Handler:** Parses JSON, validates inputs, maps domain errors to HTTP status codes.
- **Service:** Enforces application rules and pagination bounds without touching SQL or HTTP types.
- **Repository:** Runs parameterized SQL queries and filters out soft-deleted rows.

## Quickstart

1. **Spin up Postgres and configure env:**
   ```bash
   git clone https://github.com && cd Linkboard
   cp .env.example .env
   docker compose up -d
   ```

2. **Start the server:**
   ```bash
   go run ./cmd/server
   ```

## Endpoints

- `POST /bookmarks` — Save a new link (`{"title": "Go Docs", "url": "https://go.dev"}`)
- `GET /bookmarks?limit=10&offset=0` — Fetch paginated active links
- `GET /bookmarks/{id}` — Fetch a single link
- `PUT /bookmarks/{id}` — Update title or URL
- `DELETE /bookmarks/{id}` — Mark a link as deleted (`deleted_at` timestamp)

## Example

```bash
curl -s -X POST http://localhost:8080/bookmarks \
  -H "Content-Type: application/json" \
  -d '{"title":"Go Blog","url":"https://go.dev"}' | jq
```

## Status & Next Steps

- **Done:** Core bookmark CRUD, offset pagination, soft deletes, 3 versioned SQL migrations (`bookmarks`, `deleted_at`, `users`).
- **Next:** `bcrypt` password hashing, JWT auth middleware, user-scoped ownership, and `testcontainers` integration tests.
