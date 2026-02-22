package repository

import (
	"context"

	"github.com/myorg/myapp/backend/internal/domain"
)

type TaskRepository interface {
	ListTasks(ctx context.Context) ([]*domain.Task, error)
	CreateTask(ctx context.Context, title string) (*domain.Task, error)
}
