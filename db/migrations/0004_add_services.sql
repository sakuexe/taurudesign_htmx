-- +goose Up
-- +goose StatementBegin
CREATE TABLE service (
  service_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  price_cents INTEGER NOT NULL,
  sale_price_cents INTEGER NOT NULL DEFAULT 0,
  has_design BOOLEAN NOT NULL DEFAULT FALSE,
  has_printing BOOLEAN NOT NULL DEFAULT FALSE,
  has_postage BOOLEAN NOT NULL DEFAULT FALSE,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER trg_service_updated_at
AFTER UPDATE ON service
FOR EACH ROW
BEGIN
  UPDATE service SET updated_at = CURRENT_TIMESTAMP 
  WHERE name = OLD.name;
END;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER trg_service_updated_at;
DROP TABLE service;
-- +goose StatementEnd
