-- +goose Up
ALTER TABLE identity ADD COLUMN receiver INTEGER NOT NULL DEFAULT 0 CHECK (receiver IN (0, 1));

-- +goose Down
ALTER TABLE identity DROP COLUMN receiver;
