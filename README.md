# Go + React Monorepo Template

A production-ready monorepo template featuring Go (Echo + Clean Architecture) backend and React 19 (Vite + TypeScript) frontend.

## Stack

### Backend
- **Go 1.25** with Echo v4
- **Clean Architecture** (Controller → Usecase → Repository)
- **sqlc** for type-safe SQL
- **pgx/v5** for PostgreSQL
- **air** for hot-reload

### Frontend
- **React 19** with TypeScript
- **Vite 7** for build tooling
- **Tailwind CSS 4** + **shadcn/ui**
- **Biome** for lint/format
- **Vitest** + **MSW** for testing

### Infrastructure
- **PostgreSQL 17** via Docker Compose
- **golang-migrate** for database migrations

### Developer Experience
- **Claude Code** integration with hooks, rules, and skills
- **Makefile** for common tasks

## Quick Start

### 1. Use this template

Click "Use this template" on GitHub, or:

```bash
gh repo create my-project --template hytkgami/go-react-monorepo-template --clone
cd my-project
```

### 2. Rename placeholders

```bash
./scripts/rename.sh github.com/yourorg/yourproject yourproject
```

This replaces all `myorg/myapp` references with your module path and project name.

### 3. Start development

```bash
# Start PostgreSQL
make db-up

# Run migrations
make migrate-up

# Start backend (in one terminal)
make dev-backend

# Start frontend (in another terminal)
cd frontend && npm install && npm run dev
```

### 4. Verify

```bash
# Health check
curl http://localhost:8080/health

# List tasks (sample API)
curl http://localhost:8080/api/tasks
```

## Project Structure

```
.
├── backend/
│   ├── cmd/server/main.go          # Entry point, DI wiring
│   ├── db/                         # sqlc generated code
│   │   └── query/                  # SQL queries for sqlc
│   └── internal/
│       ├── config/                 # Environment config
│       ├── domain/                 # Domain models
│       ├── usecase/                # Business logic
│       ├── interfaces/
│       │   ├── controller/         # HTTP handlers
│       │   └── repository/         # Repository interfaces
│       └── infra/db/               # Repository implementations
├── frontend/
│   └── src/
│       ├── features/               # Feature modules
│       ├── shared/                 # Shared components
│       ├── components/ui/          # shadcn components
│       └── mocks/                  # MSW handlers
├── db/migrations/                  # PostgreSQL migrations
├── .claude/                        # Claude Code config
│   ├── hooks/                      # Auto-fix hooks
│   ├── rules/                      # Architecture rules
│   └── skills/                     # Development skills
├── scripts/rename.sh               # Template renaming script
├── compose.yml                     # Docker Compose
└── Makefile                        # Development commands
```

## Adding a New Domain

### Backend

1. Create domain model in `internal/domain/`
2. Define repository interface in `internal/interfaces/repository/`
3. Implement repository in `internal/infra/db/`
4. Create usecase interface + implementation in `internal/usecase/`
5. Create controller in `internal/interfaces/controller/`
6. Update aggregate files (`repositories.go`, `db.go`, `usecase.go`, `controller.go`)
7. Register routes in `main.go`

### Frontend

1. Create feature directory in `src/features/{domain}/`
2. Add types, API functions, and components
3. Add route in `src/routes.tsx`

## Available Commands

| Command | Description |
|---------|-------------|
| `make dev-frontend` | Start frontend dev server |
| `make dev-backend` | Start backend with hot-reload |
| `make db-up` | Start PostgreSQL container |
| `make db-down` | Stop PostgreSQL container |
| `make migrate-up` | Run database migrations |
| `make migrate-down` | Rollback database migrations |
| `make lint` | Run all linters |
| `make fmt` | Run all formatters |
| `make test-frontend` | Run frontend tests |

## License

MIT
