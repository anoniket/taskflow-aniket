-- name: CreateProject :one
INSERT INTO projects (name, description, owner_id)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetProjectByID :one
SELECT * FROM projects WHERE id = $1 LIMIT 1;

-- name: ListMyProjects :many
-- Projects the current user owns OR has at least one assigned task in.
SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.created_at
FROM projects p
LEFT JOIN tasks t ON t.project_id = p.id AND t.assignee_id = $1
WHERE p.owner_id = $1 OR t.id IS NOT NULL
ORDER BY p.created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountMyProjects :one
SELECT COUNT(DISTINCT p.id)::bigint AS total
FROM projects p
LEFT JOIN tasks t ON t.project_id = p.id AND t.assignee_id = $1
WHERE p.owner_id = $1 OR t.id IS NOT NULL;

-- name: UpdateProject :one
UPDATE projects
SET
    name        = COALESCE(sqlc.narg('name')::text, name),
    description = COALESCE(sqlc.narg('description')::text, description)
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: DeleteProject :exec
DELETE FROM projects WHERE id = $1;

-- name: IsProjectOwner :one
SELECT EXISTS(
    SELECT 1 FROM projects WHERE id = $1 AND owner_id = $2
) AS is_owner;

-- name: HasProjectVisibility :one
-- True if the user owns the project OR has at least one assigned task in it.
SELECT EXISTS(
    SELECT 1 FROM projects p
    LEFT JOIN tasks t ON t.project_id = p.id AND t.assignee_id = $2
    WHERE p.id = $1 AND (p.owner_id = $2 OR t.id IS NOT NULL)
) AS has_visibility;

-- name: GetProjectTaskStatusCounts :many
SELECT
    status::text AS status,
    COUNT(*)::bigint AS count
FROM tasks
WHERE project_id = $1
GROUP BY status
ORDER BY status;

-- name: GetProjectAssigneeCounts :many
SELECT
    t.assignee_id,
    u.name AS assignee_name,
    COUNT(*)::bigint AS count
FROM tasks t
LEFT JOIN users u ON u.id = t.assignee_id
WHERE t.project_id = $1
GROUP BY t.assignee_id, u.name
ORDER BY count DESC;
