-- name: CreateBoard :one
INSERT INTO board (workspace_id, name, position)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListBoards :many
SELECT * FROM board
WHERE workspace_id = $1
ORDER BY position, created_at;

-- name: GetBoard :one
SELECT * FROM board
WHERE id = $1 AND workspace_id = $2;

-- name: UpdateBoard :one
UPDATE board
SET name = $3, position = $4, updated_at = now()
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteBoard :execrows
DELETE FROM board
WHERE id = $1 AND workspace_id = $2;

-- name: MaxBoardPosition :one
SELECT COALESCE(MAX(position), 0)::double precision AS max
FROM board
WHERE workspace_id = $1;
