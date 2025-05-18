-- name: GetUsers :many
SELECT * FROM user;

-- name: GetUser :one
SELECT * FROM user
WHERE username = ? LIMIT 1;

-- name: AddUser :exec
INSERT INTO user(username, password, is_admin) 
VALUES (?, ?, ?);

-- name: UpdateUserPassword :exec
UPDATE user
SET password = ?
WHERE user_id = ?
RETURNING *;

-- name: UpdateAdminPermission :exec
UPDATE user
SET is_admin = ?
WHERE user_id = ?
RETURNING *;
