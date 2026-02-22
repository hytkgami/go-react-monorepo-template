---
paths:
  - 'backend/internal/**/*.go'
  - '!backend/internal/**/*_test.go'
  - '!backend/internal/**/*export_test.go'
  - '!backend/db/**'
---

# Backend Clean Architecture

## Layer Structure

```
domain → usecase → interfaces/repository → interfaces/controller → infra/db
```

- `internal/domain/` — Pure data structs (no logic, no methods, all fields exported, Go-native types only: string, time.Time)
- `internal/usecase/` — Business logic (interfaces + private implementations)
- `internal/interfaces/repository/` — Repository interface definitions (ports)
- `internal/interfaces/controller/` — HTTP handlers (Echo)
- `internal/infra/db/` — Repository implementations (adapters, wraps sqlc)

## Dependency Direction

- Controllers depend on usecase interfaces
- Usecases depend on repository interfaces
- `infra/db` implements repository interfaces
- Domain has no dependencies

No layer may import from a layer above it. `usecase` must never import `controller` or `infra/db`.

## File Naming

| Layer | File Pattern | Example |
|-------|-------------|---------|
| Domain | `{entity}.go` | `task.go` |
| Usecase | `{domain}_usecase.go` | `task_usecase.go` |
| Repository interface | `{entity}_repository.go` | `task_repository.go` |
| Controller | `{domain}_controller.go` | `task_controller.go` |
| Infra/DB impl | `{entity}_repository.go` | `task_repository.go` |
| Aggregate | `usecase.go`, `controller.go`, `repositories.go`, `db.go` | — |

## Interface & Struct Conventions

- **Exported interfaces**: `TaskUsecase`, `TaskController`, `TaskRepository`
- **Private implementation structs**: `taskUsecase`, `taskController`
- **Private constructors**: `newTaskUsecase(repo repository.TaskRepository) TaskUsecase`
- Constructor always returns the exported interface type, not the concrete struct

## Aggregate Structs

Each layer has an aggregate struct with exported fields holding interface types:

```go
// usecase/usecase.go
type Usecases struct {
    Task TaskUsecase
}
func InitUsecases(repos *repository.Repositories) *Usecases { ... }

// interfaces/controller/controller.go
type Controllers struct {
    Task TaskController
}
func InitControllers(usecases *usecase.Usecases) *Controllers { ... }

// interfaces/repository/repositories.go
type Repositories struct {
    Task TaskRepository
}
```

Factory functions follow the pattern `Init{Layer}()` and take the lower layer's aggregate as input.

## Route Registration

Each controller interface defines a `RegisterRoutes(g *echo.Group)` method. Routes are registered in `main.go`:

```go
controllers.Task.RegisterRoutes(e.Group("/api/tasks"))
```

## Adding a New Domain

1. Create domain model in `internal/domain/`
2. Define repository interface in `internal/interfaces/repository/`
3. Implement repository in `internal/infra/db/`
4. Create usecase interface + implementation in `internal/usecase/`
5. Create controller in `internal/interfaces/controller/`
6. Update all aggregate files and `main.go` route registration
