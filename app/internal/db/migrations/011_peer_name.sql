-- +goose Up
ALTER TABLE devices ADD COLUMN peer_name TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE devices DROP COLUMN peer_name;
