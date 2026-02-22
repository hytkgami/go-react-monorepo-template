---
paths:
  - 'backend/cmd/**/*.go'
  - 'backend/internal/**/controller.go'
  - 'backend/internal/**/usecase.go'
  - 'backend/internal/**/repositories.go'
  - 'backend/internal/**/db.go'
  - 'backend/internal/**/export_test.go'
---

# Backend DI & Wiring

## DI Chain

```
main.go → InitRepos(queries) → InitUsecases(repos) → InitControllers(usecases) → RegisterRoutes()
```

```go
// cmd/server/main.go
queries := sqlcdb.New(pool)
repos := infradb.InitRepos(queries)
usecases := usecase.InitUsecases(repos)
controllers := controller.InitControllers(usecases)

controllers.Task.RegisterRoutes(e.Group("/api/tasks"))
```

## When Adding a New Domain

Update these 4 aggregate files plus `main.go`:

1. **`interfaces/repository/repositories.go`** — Add field to `Repositories` struct
2. **`infra/db/db.go`** — Add `new{Entity}Repository(q)` call in `InitRepos()`
3. **`usecase/usecase.go`** — Add field to `Usecases` struct, wire in `InitUsecases()`
4. **`interfaces/controller/controller.go`** — Add field to `Controllers` struct, wire in `InitControllers()`
5. **`cmd/server/main.go`** — Add `controllers.{Domain}.RegisterRoutes(e.Group("/api/{path}"))`

## Repository Implementations

Infra/DB implementations wrap `*sqlcdb.Queries` and convert sqlc models to domain models:

```go
// infra/db/task_repository.go
type taskRepository struct {
    q *sqlcdb.Queries
}

func newTaskRepository(q *sqlcdb.Queries) *taskRepository {
    return &taskRepository{q: q}
}

func (r *taskRepository) ListTasks(ctx context.Context) ([]*domain.Task, error) {
    rows, err := r.q.ListTasks(ctx)
    if err != nil {
        return nil, fmt.Errorf("list tasks: %w", err)
    }
    // convert rows to domain models
}
```

Use `toDomain{Entity}()` helper functions for sqlc model to domain model conversion.

## export_test.go Pattern

Each layer exposes private constructors as package-level vars for testing:

```go
// usecase/export_test.go
package usecase

var (
    NewTaskUsecase = newTaskUsecase
)
```

```go
// interfaces/controller/export_test.go
package controller

var (
    NewTaskController = newTaskController
)
```

When adding a new domain constructor, always update the corresponding `export_test.go` in that layer.
