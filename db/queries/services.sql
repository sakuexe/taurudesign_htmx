-- name: GetServices :many
SELECT * FROM service;

-- name: GetService :one
SELECT * FROM service
WHERE service_id = ? LIMIT 1;

-- name: GetServiceByName :one
SELECT * FROM service
WHERE name = ? LIMIT 1;

-- name: AddService :exec
INSERT INTO service(name, price_cents, sale_price_cents, has_design, has_printing, has_postage) 
VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateService :exec
UPDATE service
SET name = ?, price_cents = ?, sale_price_cents = ?
WHERE service_id = ?
RETURNING *;
