-- +goose Up
ALTER TABLE devices ADD COLUMN automatic INTEGER NOT NULL DEFAULT 0 CHECK(automatic IN (0,1));
-- +goose Down
ALTER TABLE devices DROP COLUMN automatic;
