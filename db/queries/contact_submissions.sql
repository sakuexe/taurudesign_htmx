-- name: GetContactSubmissions :many
SELECT * FROM contact_submission;

-- name: CountContactSubmissions :one
SELECT count(*) FROM contact_submission;

-- name: GetContactSubmission :one
SELECT * FROM contact_submission
WHERE submission_id = ? LIMIT 1;

-- name: AddContactSubmission :exec
INSERT INTO contact_submission(email, message) 
VALUES (?, ?);
