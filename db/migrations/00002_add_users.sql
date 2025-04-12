-- +goose Up
-- +goose StatementBegin
CREATE TABLE User (
  user_id INTEGER PRIMARY KEY AUTOINCREMENT,
  username VARCHAR NOT NULL UNIQUE,
  password VARCHAR NOT NULL,
  is_admin BOOLEAN DEFAULT false NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER update_User_updated_at
AFTER UPDATE ON User
FOR EACH ROW
BEGIN
  UPDATE User SET updated_at = CURRENT_TIMESTAMP 
  WHERE user_id = OLD.user_id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TABLE User;
