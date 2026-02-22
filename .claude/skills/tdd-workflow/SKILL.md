---
name: tdd-workflow
description: Use this skill when writing new features, fixing bugs, or refactoring code. Enforces test-driven development with 80%+ coverage including unit, integration, and E2E tests.
---

# Test-Driven Development Workflow

This skill ensures all code development follows TDD principles with comprehensive test coverage.

## When to Activate

- Writing new features or functionality
- Fixing bugs or issues
- Refactoring existing code
- Adding API endpoints
- Creating new components

## Core Principles

### 1. Tests BEFORE Code

ALWAYS write tests first, then implement code to make tests pass.

### 2. Coverage Requirements

- Minimum 80% coverage (unit + integration + E2E)
- All edge cases covered
- Error scenarios tested
- Boundary conditions verified

### 3. TDD Workflow Steps

1. Write user journey / requirement
2. Generate test cases
3. Run tests (they should FAIL)
4. Implement minimal code
5. Run tests (they should PASS)
6. Refactor while keeping tests green
7. Verify coverage >= 80%

## Testing Patterns

### Backend (Go)

```go
func TestListTasks(t *testing.T) {
    t.Parallel()
    mock := &MockTaskRepository{
        ListTasksFunc: func(ctx context.Context) ([]*domain.Task, error) {
            return []*domain.Task{{ID: "1", Title: "Test"}}, nil
        },
    }
    uc := usecase.NewTaskUsecase(mock)
    tasks, err := uc.ListTasks(context.Background())
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(tasks) != 1 {
        t.Errorf("got %d tasks; want 1", len(tasks))
    }
}
```

### Frontend (Vitest + Testing Library)

```typescript
import { render, screen } from '@testing-library/react'

describe('TaskListPage', () => {
  it('renders task list', async () => {
    render(<TaskListPage />)
    expect(await screen.findByText('Sample Task')).toBeInTheDocument()
  })
})
```

## Best Practices

1. **Write Tests First** - Always TDD
2. **One Assert Per Test** - Focus on single behavior
3. **Descriptive Test Names** - Explain what's tested
4. **Arrange-Act-Assert** - Clear test structure
5. **Mock External Dependencies** - Isolate unit tests
6. **Test Edge Cases** - Null, undefined, empty, large
7. **Test Error Paths** - Not just happy paths
8. **Keep Tests Fast** - Unit tests < 50ms each
