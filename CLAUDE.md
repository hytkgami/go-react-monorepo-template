# myapp

## Project Structure

- `frontend/` — React 19 + Vite 7 + TypeScript (Biome for lint/format)
- `backend/` — Go 1.25 + Echo v4 + sqlc + pgx/v5
- `db/migrations/` — PostgreSQL 17 migration files

## Development Commands

- `make dev-frontend` / `make dev-backend` — Start dev servers
- `make db-up` / `make db-down` — Start/stop PostgreSQL container
- `make migrate-up` / `make migrate-down` — Run database migrations
- `make lint` — Run all linters (frontend + backend)
- `make fmt` — Run all formatters (frontend + backend)
- `DATABASE_URL`: `postgres://myapp:myapp@localhost:5432/myapp_dev?sslmode=disable`

## Conventions

### Commit Messages

Conventional Commits: `type(scope): description`

- Scopes: `frontend`, `backend`, `db`
- Types: `feat`, `fix`, `refactor`, `chore`, `docs`, `test`

### Branch Naming

`feature/DEV-{number}` or `feature/{short-description}`

### Code Style

- Frontend: Biome handles formatting and linting (`npm run lint:fix` in `frontend/`)
- Backend: gofmt + golangci-lint (`go tool golangci-lint run ./...` in `backend/`)

## Architecture Overview

### Backend (Clean Architecture)

```
Controller → Usecase → Repository(interface) ← infra/db
```

- `internal/interfaces/controller/` — HTTP handlers (Echo)
- `internal/usecase/` — Business logic
- `internal/interfaces/repository/` — Repository interfaces (ports)
- `internal/infra/db/` — Repository implementations (adapters, wraps sqlc)

### Frontend (Feature-based)

- `src/features/{domain}/` — Feature modules
- `src/shared/` — Shared components, hooks, utilities
