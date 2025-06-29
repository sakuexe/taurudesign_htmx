-- name: GetPrices :many
SELECT * FROM price;

-- name: GetPrice :one
SELECT * FROM price
WHERE service_name = ? LIMIT 1;

-- name: AddPrice :exec
INSERT INTO price(service_name, price_cents, sale_price_cents) 
VALUES (?, ?, ?);

-- name: UpdatePrice :exec
UPDATE price
SET price_cents = ?, sale_price_cents = ?
WHERE service_name = ?
RETURNING *;
