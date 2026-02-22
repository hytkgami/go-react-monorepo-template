package controller

import "github.com/myorg/myapp/backend/internal/usecase"

type Controllers struct {
	Task TaskController
}

func InitControllers(usecases *usecase.Usecases) *Controllers {
	return &Controllers{
		Task: newTaskController(usecases.Task),
	}
}
