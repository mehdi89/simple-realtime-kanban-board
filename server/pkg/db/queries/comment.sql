-- name: CreateComment :one
INSERT INTO comment (issue_id, author_type, author_id, content)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListCommentsByIssue :many
SELECT * FROM comment
WHERE issue_id = $1
ORDER BY created_at;

-- name: DeleteComment :execrows
DELETE FROM comment c
USING issue i
WHERE c.id = $1 AND i.id = c.issue_id AND i.workspace_id = $2;
