-- +goose Up
CREATE TABLE ContactSubmission (
  submission_id INTEGER PRIMARY KEY AUTOINCREMENT,
  email VARCHAR NOT NULL,
  message VARCHAR NOT NULL,
  handled BOOLEAN NOT NULL DEFAULT 0 CHECK (handled IN (0,1)),
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE ContactSubmission;
