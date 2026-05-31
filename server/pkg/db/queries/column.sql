-- name: CreateColumn :one
INSERT INTO "column" (board_id, name, position)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListColumnsByBoard :many
SELECT * FROM "column"
WHERE board_id = $1
ORDER BY position, created_at;

-- name: GetColumn :one
SELECT c.id, c.board_id, c.name, c.position, c.created_at
FROM "column" c
JOIN board b ON b.id = c.board_id
WHERE c.id = $1 AND b.workspace_id = $2;

-- name: UpdateColumn :one
UPDATE "column" c
SET name = $3, position = $4
FROM board b
WHERE c.id = $1 AND b.id = c.board_id AND b.workspace_id = $2
RETURNING c.id, c.board_id, c.name, c.position, c.created_at;

-- name: DeleteColumn :execrows
DELETE FROM "column" c
USING board b
WHERE c.id = $1 AND b.id = c.board_id AND b.workspace_id = $2;

-- name: MaxColumnPosition :one
SELECT COALESCE(MAX(position), 0)::double precision AS max
FROM "column"
WHERE board_id = $1;
