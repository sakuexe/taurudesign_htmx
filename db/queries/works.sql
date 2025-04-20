-- name: GetWorks :many
SELECT * FROM Work;

-- name: CountWorks :one
SELECT count(*) FROM Work;

-- name: GetWork :one
SELECT * FROM Work
WHERE work_id = ? LIMIT 1;

-- name: AddWork :exec
INSERT INTO Work(name, description, material, size, price, model_url, model_color) 
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: AddWorkImage :exec
INSERT INTO WorkImage(work_id, image_url)
VALUES (?, ?);

-- name: GetWorkImages :many
SELECT img.image_url
FROM Work work
INNER JOIN WorkImage img ON work.work_id = img.work_id
WHERE work.work_id = ?;

-- name: GetWorkThumbnails :many
SELECT 
  work.work_id, 
  work.name, 
  COALESCE(img.image_url, '') AS image
FROM Work work
LEFT JOIN WorkImage img ON img.work_id = work.work_id
-- get the first work image that has the same work_id
AND img.work_image_id = (
  SELECT MIN(work_image_id)
  FROM WorkImage
  WHERE work_id = work.work_id
)
LIMIT ?;

-- name: GetAdditionalWorkThumbnails :many
SELECT 
  work.work_id, 
  work.name, 
  COALESCE(img.image_url, '') AS image
FROM Work work
LEFT JOIN WorkImage img ON img.work_id = work.work_id
-- get the first work image that has the same work_id
AND img.work_image_id = (
  SELECT MIN(work_image_id)
  FROM WorkImage
  WHERE work_id = work.work_id
)
WHERE work.work_id != ? -- do not include the current work
ORDER BY work.updated_at DESC
LIMIT ?;

-- name: GetAllWorkImages :many
SELECT img.image_url
FROM Work work
INNER JOIN WorkImage img ON work.work_id = img.work_id;
