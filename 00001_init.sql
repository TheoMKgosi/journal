-- +goose Up
SELECT 'up SQL query';
CREATE TABLE IF NOT EXIST entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title text,
    content text,
);
-- +goose Down
SELECT 'down SQL query';
DROP TABLE entries;
