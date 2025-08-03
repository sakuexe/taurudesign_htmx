-- +goose Up
-- +goose StatementBegin
CREATE TABLE work (
  work_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  description TEXT NOT NULL,
  material_id INTEGER NOT NULL,
  size TEXT,
  price REAL,
  model_url TEXT,
  model_color TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (material_id) REFERENCES material(material_id)
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER trg_work_updated_at
AFTER UPDATE ON work
FOR EACH ROW
BEGIN
  UPDATE work SET updated_at = CURRENT_TIMESTAMP WHERE work_id = OLD.work_id;
END;

CREATE TABLE work_image (
  work_image_id INTEGER PRIMARY KEY AUTOINCREMENT,
  work_id INTEGER NOT NULL,
  image_url TEXT NOT NULL,
  FOREIGN KEY (work_id) REFERENCES work(work_id) 
    ON DELETE CASCADE
    ON UPDATE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop child table first due to foreign key constraint
DROP TABLE IF EXISTS work_image;
DROP TRIGGER IF EXISTS trg_work_updated_at;
DROP TABLE IF EXISTS work;

-- +goose StatementEnd
