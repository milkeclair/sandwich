-- +goose Up
ALTER TABLE devices ADD COLUMN screen BLOB;

-- +goose Down
ALTER TABLE devices DROP COLUMN screen;
