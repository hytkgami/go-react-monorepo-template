---
name: golang-testing
description: Go testing patterns including table-driven tests, subtests, benchmarks, fuzzing, and test coverage. Follows TDD methodology with idiomatic Go practices.
---

# Go Testing Patterns

Comprehensive Go testing patterns for writing reliable, maintainable tests following TDD methodology.

## When to Activate

- Writing new Go functions or methods
- Adding test coverage to existing code
- Creating benchmarks for performance-critical code
- Implementing fuzz tests for input validation
- Following TDD workflow in Go projects

## TDD Workflow for Go

### The RED-GREEN-REFACTOR Cycle

```
RED     → Write a failing test first
GREEN   → Write minimal code to pass the test
REFACTOR → Improve code while keeping tests green
REPEAT  → Continue with next requirement
```

## Table-Driven Tests

The standard pattern for Go tests:

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -1, -2, -3},
        {"zero values", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Add(tt.a, tt.b)
            if got != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d",
                    tt.a, tt.b, got, tt.expected)
            }
        })
    }
}
```

## Mocking with Interfaces

```go
type MockTaskRepository struct {
    ListTasksFunc  func(ctx context.Context) ([]*domain.Task, error)
    CreateTaskFunc func(ctx context.Context, title string) (*domain.Task, error)
}

func (m *MockTaskRepository) ListTasks(ctx context.Context) ([]*domain.Task, error) {
    return m.ListTasksFunc(ctx)
}
```

## Best Practices

- Write tests FIRST (TDD)
- Use table-driven tests for comprehensive coverage
- Test behavior, not implementation
- Use `t.Helper()` in helper functions
- Use `t.Parallel()` for independent tests
- Clean up resources with `t.Cleanup()`

## Testing Commands

```bash
go test ./...                    # Run all tests
go test -v ./...                 # Verbose output
go test -run TestAdd ./...       # Specific test
go test -race ./...              # Race detection
go test -cover ./...             # Coverage
go test -bench=. -benchmem ./... # Benchmarks
```
