-- +goose Up
-- +goose StatementBegin
CREATE TABLE Work (
  work_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name VARCHAR(255) NOT NULL,
  description TEXT NOT NULL,
  material VARCHAR(255) NOT NULL,
  size VARCHAR(255),
  price float,
  model_url VARCHAR(512),
  model_color VARCHAR(255),
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER trg_work_updated_at
AFTER UPDATE ON Work
FOR EACH ROW
BEGIN
  UPDATE Work SET updated_at = CURRENT_TIMESTAMP WHERE work_id = OLD.work_id;
END;

CREATE TABLE WorkImage (
  work_image_Id INTEGER PRIMARY KEY AUTOINCREMENT,
  work_id INTEGER NOT NULL,
  image_url VARCHAR NOT NULL,
  CONSTRAINT FK_workId FOREIGN KEY (work_id)
  FOREIGN KEY (work_id) REFERENCES work(work_id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop child table first due to foreign key constraint
DROP TABLE IF EXISTS work_image;
DROP TRIGGER IF EXISTS trg_work_updated_at;
DROP TABLE IF EXISTS work;

-- +goose StatementEnd
