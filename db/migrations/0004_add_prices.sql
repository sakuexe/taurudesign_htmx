-- +goose Up
-- +goose StatementBegin
CREATE TABLE price (
  service_name TEXT PRIMARY KEY UNIQUE,
  price_cents INTEGER NOT NULL,
  sale_price_cents INTEGER NOT NULL DEFAULT 0,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER trg_price_updated_at
AFTER UPDATE ON price
FOR EACH ROW
BEGIN
  UPDATE price SET updated_at = CURRENT_TIMESTAMP 
  WHERE service_name = OLD.service_name;
END;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER trg_price_updated_at;
DROP TABLE price;
-- +goose StatementEnd
