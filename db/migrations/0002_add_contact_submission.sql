-- +goose Up
CREATE TABLE contact_submission (
  submission_id INTEGER PRIMARY KEY AUTOINCREMENT,
  email VARCHAR(255) NOT NULL,
  message TEXT NOT NULL,
  handled BOOLEAN NOT NULL DEFAULT 0 CHECK (handled IN (0,1)),
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE contact_submission;
