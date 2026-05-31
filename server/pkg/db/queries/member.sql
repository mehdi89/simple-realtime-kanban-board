-- name: CreateMember :one
INSERT INTO member (workspace_id, user_id, role)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetMembership :one
SELECT * FROM member
WHERE workspace_id = $1 AND user_id = $2;

-- name: MemberExistsInWorkspace :one
SELECT EXISTS (
    SELECT 1 FROM member WHERE id = $1 AND workspace_id = $2
) AS exists;

-- name: ListWorkspaceMembers :many
SELECT m.id AS member_id, m.role, u.id AS user_id, u.name, u.email
FROM member m
JOIN "user" u ON u.id = m.user_id
WHERE m.workspace_id = $1
ORDER BY u.name, u.email;

-- name: ListWorkspacesForUser :many
SELECT
    w.id         AS id,
    w.name       AS name,
    w.slug       AS slug,
    w.created_at AS created_at,
    m.role       AS role
FROM workspace w
JOIN member m ON m.workspace_id = w.id
WHERE m.user_id = $1
ORDER BY w.created_at ASC;
