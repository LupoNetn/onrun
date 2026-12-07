-- name: CreateUser :one
INSERT INTO users (
    fullname, email, password_hash
) VALUES (
    $1, $2, $3
) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT id, fullname, email, created_at, updated_at FROM users
WHERE id = $1
LIMIT 1;
