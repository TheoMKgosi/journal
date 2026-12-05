-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXISTS summary (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  content TEXT NOT NULL,
  entries_id INTEGER,
  CONSTRAINT fk_entries FOREIGN KEY (entries_id)
    REFERENCES entries(id)
);

-- +goose Down
SELECT 'down SQL query';
DROP TABLE summary;
