package usecase

import "github.com/myorg/myapp/backend/internal/interfaces/repository"

type Usecases struct {
	Task TaskUsecase
}

func InitUsecases(repos *repository.Repositories) *Usecases {
	return &Usecases{
		Task: newTaskUsecase(repos.Task),
	}
}
