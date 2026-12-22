-- +goose Up
CREATE TABLE identity (
  id INTEGER PRIMARY KEY CHECK(id = 1),
  sealed BLOB CHECK(sealed IS NULL OR length(sealed) = 60)
);
-- 移行した端末は明示的に再登録するまで既存のOS鍵で署名する。
INSERT INTO identity(id, sealed) VALUES (1, NULL);

-- +goose Down
UPDATE devices SET binding = '', automatic = 0;
DROP TABLE identity;
