-- name: GetUsers :many
SELECT * FROM User;

-- name: GetUser :one
SELECT * FROM User
WHERE username = ? LIMIT 1;

-- name: AddUser :exec
INSERT INTO User(username, password, is_admin) 
VALUES (?, ?, ?);

-- name: UpdateUserPassword :exec
UPDATE User
SET password = ?
WHERE user_id = ?
RETURNING *;

-- name: UpdateAdminPermission :exec
UPDATE User
SET is_admin = ?
WHERE user_id = ?
RETURNING *;
