-- +goose Up
-- +goose StatementBegin
CREATE TABLE Work (
  work_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name VARCHAR NOT NULL,
  description VARCHAR NOT NULL,
  material VARCHAR NOT NULL,
  size VARCHAR,
  price float,
  model_url VARCHAR,
  model_color VARCHAR,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER update_Work_updated_at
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
  REFERENCES Work(work_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE Work;
DROP TABLE WorkImage;
-- +goose StatementEnd
