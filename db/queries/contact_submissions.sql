-- name: GetContactSubmissions :many
SELECT * FROM ContactSubmission;

-- name: CountContactSubmissions :one
SELECT count(*) FROM ContactSubmission;

-- name: GetContactSubmission :one
SELECT * FROM ContactSubmission
WHERE submission_id = ? LIMIT 1;

-- name: AddContactSubmission :exec
INSERT INTO ContactSubmission(email, message) 
VALUES (?, ?);
