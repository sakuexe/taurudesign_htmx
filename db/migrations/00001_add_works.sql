-- +goose Up
-- +goose StatementBegin
CREATE TABLE Work (
  workId INTEGER PRIMARY KEY AUTOINCREMENT,
  name VARCHAR NOT NULL,
  description VARCHAR NOT NULL,
  material VARCHAR NOT NULL,
  size VARCHAR,
  price float
);

CREATE TABLE WorkImage (
  workImageId INTEGER PRIMARY KEY AUTOINCREMENT,
  workId INTEGER NOT NULL,
  imageUrl VARCHAR NOT NULL,
  CONSTRAINT FK_workId FOREIGN KEY (workId)
  REFERENCES Work(workId)
);
-- +goose StatementEnd

-- +goose Down
DROP TABLE Work;
DROP TABLE WorkImage;
