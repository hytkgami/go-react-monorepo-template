---
paths:
  - 'backend/internal/**/*.go'
  - '!backend/internal/**/*_test.go'
  - '!backend/db/**'
---

# Backend Error Handling

## Sentinel Errors

Define business rule violations as package-level `var` in the usecase package:

```go
// usecase/task_usecase.go
var ErrTaskNotFound = errors.New("task not found")
```

## Error Wrapping by Layer

### Repository (infra/db)

Wrap errors with the operation name:

```go
func (r *taskRepository) ListTasks(ctx context.Context) ([]*domain.Task, error) {
    rows, err := r.q.ListTasks(ctx)
    if err != nil {
        return nil, fmt.Errorf("list tasks: %w", err)
    }
    return toDomainTasks(rows), nil
}
```

### Usecase

Wrap infrastructure errors with the method call context:

```go
tasks, err := uc.taskRepo.ListTasks(ctx)
if err != nil {
    return nil, fmt.Errorf("taskRepo.ListTasks: %w", err)
}
```

Return sentinel errors for business rule violations:

```go
if task == nil {
    return nil, ErrTaskNotFound
}
```

### Controller

Map sentinel errors to HTTP status codes using `errors.Is()`:

```go
task, err := tc.taskUsecase.GetTask(c.Request().Context(), id)
if err != nil {
    if errors.Is(err, usecase.ErrTaskNotFound) {
        return echo.NewHTTPError(http.StatusNotFound, "task not found")
    }
    return echo.NewHTTPError(http.StatusInternalServerError, "failed to get task")
}
```

For unrecognized errors, return generic messages to avoid leaking internals:

```go
return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
```

## Rules

- Controllers never expose internal error details in 500 responses — use generic messages
- Usecases always wrap errors with `fmt.Errorf("{source}.{Method}: %w", err)` for traceability
- Repository implementations wrap errors with `fmt.Errorf("{operation}: %w", err)`
- Use `errors.Is()` for sentinel error checks, never string comparison
- Sentinel error names follow `Err{Description}` convention (e.g., `ErrTaskNotFound`)
