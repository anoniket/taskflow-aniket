-- name: CreateTask :one
INSERT INTO tasks (
    title, description, status, priority,
    project_id, assignee_id, creator_id, due_date
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetTaskByID :one
SELECT * FROM tasks WHERE id = $1 LIMIT 1;

-- name: ListTasksByProject :many
SELECT * FROM tasks
WHERE project_id = sqlc.arg('project_id')
  AND (sqlc.narg('status')::task_status IS NULL OR status = sqlc.narg('status')::task_status)
  AND (sqlc.narg('assignee_id')::uuid IS NULL OR assignee_id = sqlc.narg('assignee_id')::uuid)
ORDER BY created_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountTasksByProject :one
SELECT COUNT(*)::bigint AS total FROM tasks
WHERE project_id = sqlc.arg('project_id')
  AND (sqlc.narg('status')::task_status IS NULL OR status = sqlc.narg('status')::task_status)
  AND (sqlc.narg('assignee_id')::uuid IS NULL OR assignee_id = sqlc.narg('assignee_id')::uuid);

-- name: GetProjectTasks :many
-- All tasks in a project, no filters. Used by GET /projects/:id to return tasks inline.
SELECT * FROM tasks WHERE project_id = $1 ORDER BY created_at DESC;

-- name: UpdateTask :one
-- Partial update. Nullable fields use CASE WHEN with an explicit 'clear_*'
-- boolean so the caller can distinguish 'leave unchanged' from 'set to NULL'.
-- JSON's NULL and 'field absent' collapse to the same value in Go's default
-- decoder, so boolean flags are the simplest way to express the three states.
UPDATE tasks
SET
    title       = COALESCE(sqlc.narg('title')::text, title),
    description = COALESCE(sqlc.narg('description')::text, description),
    status      = COALESCE(sqlc.narg('status')::task_status, status),
    priority    = COALESCE(sqlc.narg('priority')::task_priority, priority),
    assignee_id = CASE
        WHEN sqlc.arg('clear_assignee')::boolean THEN NULL
        ELSE COALESCE(sqlc.narg('assignee_id')::uuid, assignee_id)
    END,
    due_date    = CASE
        WHEN sqlc.arg('clear_due_date')::boolean THEN NULL
        ELSE COALESCE(sqlc.narg('due_date')::date, due_date)
    END
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteTask :exec
DELETE FROM tasks WHERE id = $1;
