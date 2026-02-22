package db

import (
	sqlcdb "github.com/myorg/myapp/backend/db"
	"github.com/myorg/myapp/backend/internal/interfaces/repository"
)

func InitRepos(q *sqlcdb.Queries) *repository.Repositories {
	return &repository.Repositories{
		Task: newTaskRepository(q),
	}
}
