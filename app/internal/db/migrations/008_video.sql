-- +goose Up
ALTER TABLE devices ADD COLUMN resolution TEXT NOT NULL DEFAULT 'auto'
    CHECK(resolution IN ('auto','0','480','720','900','1080','1440','2160'));
ALTER TABLE devices ADD COLUMN fps INTEGER NOT NULL DEFAULT 30 CHECK(fps IN (30,60));

-- +goose Down
ALTER TABLE devices DROP COLUMN fps;
ALTER TABLE devices DROP COLUMN resolution;
