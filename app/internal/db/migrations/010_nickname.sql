-- +goose Up
ALTER TABLE identity ADD COLUMN nickname TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE identity DROP COLUMN nickname;
