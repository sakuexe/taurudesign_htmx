-- +goose Up
CREATE TABLE work (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name VARCHAR NOT NULL,
  description VARCHAR NOT NULL,
  material VARCHAR NOT NULL,
  size VARCHAR,
  price float
);

-- +goose Down
DROP TABLE work;
