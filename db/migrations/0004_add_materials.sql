-- +goose Up
-- +goose StatementBegin
CREATE TABLE material (
  material_id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  price_cents INTEGER NOT NULL,
  description TEXT,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER trg_material_updated_at
AFTER UPDATE ON material
FOR EACH ROW
BEGIN
  UPDATE material SET updated_at = CURRENT_TIMESTAMP 
    WHERE material_id = OLD.material_id;
END;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop child table first due to foreign key constraint
DROP TRIGGER IF EXISTS trg_material_updated_at;
DROP TABLE IF EXISTS material;

-- +goose StatementEnd
