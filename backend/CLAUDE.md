# Backend Rules

## Directory Structure

```
backend/
├─ cmd/server/main.go          # Entry point, DI wiring
└─ internal/
   ├─ usecase/                  # Business logic (no HTTP/DB imports)
   │  └─ {domain}.go
   ├─ interfaces/
   │  ├─ controller/            # Echo HTTP handlers
   │  │  └─ {domain}.go
   │  └─ repository/            # Repository interfaces
   │     └─ {domain}.go
   └─ infra/
      └─ db/                    # sqlc-backed repository implementations
         └─ {domain}.go
```

## Layer Rules

- **Controller**: Parse HTTP requests, call usecase, return HTTP responses. No business logic.
- **Usecase**: Pure business logic. Depends only on repository interfaces, not concrete DB.
- **Repository interface**: Defined in `internal/interfaces/repository/`. One interface per domain.
- **infra/db**: Implements repository interfaces using sqlc-generated Queries.

## Error Handling

- Define domain errors in usecase layer (e.g., `ErrNotFound`, `ErrUnauthorized`)
- Controller maps domain errors to HTTP status codes
- Use Echo's `HTTPError` for HTTP-specific errors
- Always wrap errors with context: `fmt.Errorf("operation: %w", err)`
- Never expose internal error details to API responses

## sqlc

- Generated code lives in `backend/db/` (do NOT edit manually)
- Regenerate with: `go tool sqlc generate` (from `backend/`)
- SQL queries in `backend/db/query/*.sql`

## Testing

- Framework: Go standard `testing` package
- Test files: `*_test.go` next to source files
- Use interfaces for mocking (no mocking libraries required)
- Run: `go test ./...`

## Code Style

- `gofmt` for formatting (auto-applied by hooks)
- `go tool golangci-lint` for linting
- Follow Go standard project layout conventions
- Use `context.Context` as first parameter for functions that do I/O
