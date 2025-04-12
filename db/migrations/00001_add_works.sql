-- +goose Up
-- +goose StatementBegin
CREATE TABLE Work (
  workId INTEGER PRIMARY KEY AUTOINCREMENT,
  name VARCHAR NOT NULL,
  description VARCHAR NOT NULL,
  material VARCHAR NOT NULL,
  size VARCHAR,
  price float,
  createdAt DATETIME DEFAULT CURRENT_TIMESTAMP,
  updatedAt DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER update_Work_updated_at
AFTER UPDATE ON Work
FOR EACH ROW
BEGIN
  UPDATE Work SET updatedAt = CURRENT_TIMESTAMP WHERE workId = OLD.workId;
END;

CREATE TABLE WorkImage (
  workImageId INTEGER PRIMARY KEY AUTOINCREMENT,
  workId INTEGER NOT NULL,
  imageUrl VARCHAR NOT NULL,
  CONSTRAINT FK_workId FOREIGN KEY (workId)
  REFERENCES Work(workId)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE Work;
DROP TABLE WorkImage;
-- +goose StatementEnd
