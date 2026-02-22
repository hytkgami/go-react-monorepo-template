package db

import (
	"context"
	"fmt"

	sqlcdb "github.com/myorg/myapp/backend/db"
	"github.com/myorg/myapp/backend/internal/domain"
)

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

	tasks := make([]*domain.Task, len(rows))
	for i, row := range rows {
		tasks[i] = toDomainTask(row)
	}
	return tasks, nil
}

func (r *taskRepository) CreateTask(ctx context.Context, title string) (*domain.Task, error) {
	row, err := r.q.CreateTask(ctx, title)
	if err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}
	return toDomainTask(row), nil
}

func toDomainTask(row sqlcdb.Task) *domain.Task {
	return &domain.Task{
		ID:        row.ID.String(),
		Title:     row.Title,
		Status:    row.Status,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}
}
