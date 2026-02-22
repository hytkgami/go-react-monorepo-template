-- name: ListTasks :many
SELECT id, title, status, created_at, updated_at
FROM tasks
ORDER BY created_at DESC;

-- name: CreateTask :one
INSERT INTO tasks (title)
VALUES ($1)
RETURNING id, title, status, created_at, updated_at;
