-- +goose Up
-- +goose StatementBegin
CREATE TABLE user (
  user_id INTEGER PRIMARY KEY AUTOINCREMENT,
  username VARCHAR(255) NOT NULL UNIQUE,
  password VARCHAR(255) NOT NULL,
  is_admin BOOLEAN DEFAULT false NOT NULL,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Trigger to update `updatedAt` on row updates
-- this is because sqlite does not include built in triggers for these
CREATE TRIGGER trg_user_updated_at
AFTER UPDATE ON user
FOR EACH ROW
BEGIN
  UPDATE user SET updated_at = CURRENT_TIMESTAMP 
  WHERE user_id = OLD.user_id;
END;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE user;
DROP TRIGGER trg_user_updated_at;
-- +goose StatementEnd
