-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, email, hashed_passwords)
VALUES(
    gen_random_uuid(),
    NOW(),
    NOW(),
    $1,
    $2
)
RETURNING *;

-- name: ResetUsers :exec
DELETE FROM users;

-- name: Login :one
SELECT * 
FROM users
WHERE email = $1;


-- name: UpdateUser :one
UPDATE users
SET hashed_passwords = $1, email = $2, updated_at = NOW()
WHERE id = $3
RETURNING *;
