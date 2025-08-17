-- name: GetWorks :many
SELECT * FROM work;

-- name: CountWorks :one
SELECT count(*) FROM work;

-- name: GetWork :one
SELECT
  w.work_id,
  w.name,
  w.description,
  w.material_id,
  w.size,
  w.price,
  w.model_url,
  w.model_color,
  w.created_at,
  w.updated_at,
  m.material_id   AS material_material_id,
  m.name          AS material_name,
  m.price_cents          AS material_price_cents,
  m.description   AS material_description
FROM work AS w
JOIN material AS m
  ON m.material_id = w.material_id
WHERE w.work_id = ?
LIMIT 1;

-- name: AddWork :exec
INSERT INTO work(name, description, material_id, size, price, model_url, model_color) 
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: UpdateWork :one
UPDATE work
SET name = ?, price = ?, description = ?
WHERE work_id = ?
RETURNING *;

-- name: AddWorkImage :exec
INSERT INTO work_image(work_id, image_url)
VALUES (?, ?);

-- name: GetWorkImages :many
SELECT img.image_url
FROM work work
INNER JOIN work_image img ON work.work_id = img.work_id
WHERE work.work_id = ?;

-- name: GetWorkThumbnails :many
SELECT 
  work.work_id, 
  work.name, 
  COALESCE(img.image_url, '') AS image
FROM work work
LEFT JOIN work_image img ON img.work_id = work.work_id
-- get the first work image that has the same work_id
AND img.work_image_id = (
  SELECT MIN(work_image_id)
  FROM work_image
  WHERE work_id = work.work_id
)
LIMIT ?;

-- name: GetAdditionalWorkThumbnails :many
SELECT 
  work.work_id, 
  work.name, 
  COALESCE(img.image_url, '') AS image
FROM work work
LEFT JOIN work_image img ON img.work_id = work.work_id
-- get the first work image that has the same work_id
AND img.work_image_id = (
  SELECT MIN(work_image_id)
  FROM work_image
  WHERE work_id = work.work_id
)
WHERE work.work_id != ? -- do not include the current work
ORDER BY work.updated_at DESC
LIMIT ?;

-- name: GetAllWorkImages :many
SELECT img.image_url
FROM work work
INNER JOIN work_image img ON work.work_id = img.work_id;
