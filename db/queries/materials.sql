-- name: GetMaterials :many
SELECT * FROM material;

-- name: CountMaterials :one
SELECT count(*) FROM material;

-- name: AddMaterial :exec
INSERT INTO material(name, price_cents, description) 
VALUES (?, ?, ?);
