-- name: CreateUser :one
INSERT INTO "user" (email, hashed_password, name)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM "user"
WHERE lower(email) = lower($1);

-- name: GetUserByID :one
SELECT * FROM "user"
WHERE id = $1;
