-- name: CreateActivity :one
INSERT INTO activity (
    workspace_id, actor_type, actor_id, resource, action, board_id, issue_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListActivityByWorkspace :many
SELECT
    a.id,
    a.workspace_id,
    a.actor_type,
    a.actor_id,
    a.resource,
    a.action,
    a.board_id,
    a.issue_id,
    a.created_at,
    COALESCE(u.name, '')  AS actor_name,
    COALESCE(u.email, '') AS actor_email
FROM activity a
LEFT JOIN member m ON m.id = a.actor_id
LEFT JOIN "user" u ON u.id = m.user_id
WHERE a.workspace_id = $1
ORDER BY a.created_at DESC
LIMIT $2;
