-- +goose Up
SELECT 'up SQL query';
CREATE TABLE entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title text,
    content text
    
);
-- +goose Down
SELECT 'down SQL query';
