package usecase

import (
	"context"
	"fmt"

	"github.com/myorg/myapp/backend/internal/domain"
	"github.com/myorg/myapp/backend/internal/interfaces/repository"
)

type TaskUsecase interface {
	ListTasks(ctx context.Context) ([]*domain.Task, error)
	CreateTask(ctx context.Context, title string) (*domain.Task, error)
}

type taskUsecase struct {
	taskRepo repository.TaskRepository
}

func newTaskUsecase(taskRepo repository.TaskRepository) TaskUsecase {
	return &taskUsecase{taskRepo: taskRepo}
}

func (uc *taskUsecase) ListTasks(ctx context.Context) ([]*domain.Task, error) {
	tasks, err := uc.taskRepo.ListTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("taskRepo.ListTasks: %w", err)
	}
	return tasks, nil
}

func (uc *taskUsecase) CreateTask(ctx context.Context, title string) (*domain.Task, error) {
	task, err := uc.taskRepo.CreateTask(ctx, title)
	if err != nil {
		return nil, fmt.Errorf("taskRepo.CreateTask: %w", err)
	}
	return task, nil
}
