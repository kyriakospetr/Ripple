-- name: GetActiveUserByID :one
SELECT * FROM users
WHERE id = $1 AND status = 'active';

-- name: CreateUser :one
INSERT INTO users (
    username,
    email,
    first_name,
    last_name,
    date_of_birth,
    password_hash
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;
