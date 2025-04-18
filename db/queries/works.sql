-- name: GetWorks :many
SELECT * FROM Work;

-- name: CountWorks :one
SELECT count(*) FROM Work;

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

-- name: GetWorkThumbnails :many
SELECT 
  work.workId, 
  work.name, 
  COALESCE(img.imageUrl, '') AS image
FROM Work work
LEFT JOIN WorkImage img ON img.workId = work.workId
-- get the first work image that has the same workId
AND img.workImageId = (
  SELECT MIN(workImageId)
  FROM WorkImage
  WHERE workId = work.workId
)
LIMIT ?;

-- name: GetAdditionalWorkThumbnails :many
SELECT 
  work.workId, 
  work.name, 
  COALESCE(img.imageUrl, '') AS image
FROM Work work
LEFT JOIN WorkImage img ON img.workId = work.workId
-- get the first work image that has the same workId
AND img.workImageId = (
  SELECT MIN(workImageId)
  FROM WorkImage
  WHERE workId = work.workId
)
WHERE work.workId != ? -- do not include the current work
ORDER BY work.updatedAt DESC
LIMIT ?;

-- name: GetAllWorkImages :many
SELECT img.imageUrl
FROM Work work
INNER JOIN WorkImage img ON work.workId = img.workId;
