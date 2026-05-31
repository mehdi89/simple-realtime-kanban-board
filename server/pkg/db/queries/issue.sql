-- name: CreateIssue :one
INSERT INTO issue (
    workspace_id, board_id, column_id, title, content, position, creator_type, creator_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetIssue :one
SELECT * FROM issue
WHERE id = $1 AND workspace_id = $2;

-- name: ListIssuesByBoard :many
SELECT * FROM issue
WHERE board_id = $1 AND workspace_id = $2
ORDER BY column_id, position, created_at;

-- name: UpdateIssue :one
UPDATE issue
SET title = $3, content = $4, updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: MoveIssue :one
UPDATE issue
SET column_id = $3, position = $4, updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: AssignIssue :one
UPDATE issue
SET assignee_type = $3, assignee_id = $4, updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteIssue :execrows
DELETE FROM issue
WHERE id = $1 AND workspace_id = $2;

-- name: MaxIssuePosition :one
SELECT COALESCE(MAX(position), 0)::double precision AS max
FROM issue
WHERE column_id = $1;
