-- name: CreateLabel :one
INSERT INTO label (workspace_id, name, color)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListLabels :many
SELECT * FROM label
WHERE workspace_id = $1
ORDER BY name;

-- name: GetLabel :one
SELECT * FROM label
WHERE id = $1 AND workspace_id = $2;

-- name: UpdateLabel :one
UPDATE label
SET name = $3, color = $4
WHERE id = $1 AND workspace_id = $2
RETURNING *;

-- name: DeleteLabel :execrows
DELETE FROM label
WHERE id = $1 AND workspace_id = $2;

-- name: AddIssueLabel :exec
INSERT INTO issue_label (issue_id, label_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveIssueLabel :execrows
DELETE FROM issue_label
WHERE issue_id = $1 AND label_id = $2;

-- name: ListLabelsForIssue :many
SELECT l.* FROM label l
JOIN issue_label il ON il.label_id = l.id
WHERE il.issue_id = $1
ORDER BY l.name;

-- name: ListIssueLabelsByBoard :many
SELECT il.issue_id, il.label_id
FROM issue_label il
JOIN issue i ON i.id = il.issue_id
WHERE i.board_id = $1 AND i.workspace_id = $2;
