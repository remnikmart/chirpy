-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, hashed_password)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING id, created_at, updated_at, email, is_chirpy_red
;

-- name: UpdateUser :one
UPDATE users
SET email = $2,
    hashed_password = $3,
    updated_at = $4
WHERE id = $1
RETURNING id, created_at, updated_at, email, is_chirpy_red
;

-- name: DeleteAllUsers :exec
DELETE FROM users;

-- name: CheckUserCreds :one
SELECT *
FROM users
WHERE email = $1
;

-- name: SetUsersChirpyRed :one
UPDATE users
SET is_chirpy_red = $2,
    updated_at = $3
WHERE id = $1
RETURNING id, created_at, updated_at, email, is_chirpy_red
;
