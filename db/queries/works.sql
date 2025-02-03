-- name: GetWorks :many
SELECT * FROM work;

-- name: GetWork :one
SELECT * FROM work
WHERE id = ? LIMIT 1;

-- name: AddWork :exec
INSERT INTO work(name, description, material, size, price) 
VALUES (?, ?, ?, ?, ?);
