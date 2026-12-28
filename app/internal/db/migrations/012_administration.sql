-- +goose Up
ALTER TABLE devices ADD COLUMN administrative INTEGER NOT NULL DEFAULT 0 CHECK (administrative IN (0, 1));

-- +goose Down
ALTER TABLE devices DROP COLUMN administrative;
