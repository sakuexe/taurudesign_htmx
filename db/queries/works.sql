-- name: GetWorks :many
SELECT * FROM Work;

-- name: GetWork :one
SELECT * FROM Work
WHERE workId = ? LIMIT 1;

-- name: AddWork :exec
INSERT INTO Work(name, description, material, size, price) 
VALUES (?, ?, ?, ?, ?);

-- name: AddWorkImage :exec
INSERT INTO WorkImage(workId, imageUrl)
VALUES (?, ?);

-- name: GetWorkImages :many
SELECT img.imageUrl
FROM Work work
INNER JOIN WorkImage img ON work.workId = img.workId
WHERE work.workId = ?;
