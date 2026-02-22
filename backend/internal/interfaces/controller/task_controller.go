package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/myorg/myapp/backend/internal/usecase"
)

type TaskController interface {
	RegisterRoutes(g *echo.Group)
}

type taskController struct {
	taskUsecase usecase.TaskUsecase
}

func newTaskController(taskUsecase usecase.TaskUsecase) TaskController {
	return &taskController{taskUsecase: taskUsecase}
}

func (tc *taskController) RegisterRoutes(g *echo.Group) {
	g.GET("", tc.listTasks)
	g.POST("", tc.createTask)
}

func (tc *taskController) listTasks(c echo.Context) error {
	tasks, err := tc.taskUsecase.ListTasks(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to list tasks")
	}

	type taskResponse struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	resp := make([]taskResponse, len(tasks))
	for i, t := range tasks {
		resp[i] = taskResponse{
			ID:        t.ID,
			Title:     t.Title,
			Status:    t.Status,
			CreatedAt: t.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt: t.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	return c.JSON(http.StatusOK, resp)
}

type createTaskRequest struct {
	Title string `json:"title"`
}

func (tc *taskController) createTask(c echo.Context) error {
	var req createTaskRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if req.Title == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "title is required")
	}

	task, err := tc.taskUsecase.CreateTask(c.Request().Context(), req.Title)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to create task")
	}

	type taskResponse struct {
		ID        string `json:"id"`
		Title     string `json:"title"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	return c.JSON(http.StatusCreated, taskResponse{
		ID:        task.ID,
		Title:     task.Title,
		Status:    task.Status,
		CreatedAt: task.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: task.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	})
}
