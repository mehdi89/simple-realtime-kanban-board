-- name: CreateWorkspace :one
INSERT INTO workspace (name, slug)
VALUES ($1, $2)
RETURNING *;

-- name: GetWorkspaceByID :one
SELECT * FROM workspace
WHERE id = $1;

-- name: WorkspaceSlugExists :one
SELECT EXISTS (SELECT 1 FROM workspace WHERE slug = $1) AS exists;
