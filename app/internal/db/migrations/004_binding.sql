-- +goose Up
ALTER TABLE devices ADD COLUMN binding TEXT NOT NULL DEFAULT '' CHECK(length(binding) IN (0,64));
-- 以前の登録には両端の登録識別子がないため、次の照合まで自動許可を停止する。
UPDATE devices SET automatic = 0;

-- +goose Down
UPDATE devices SET automatic = 0;
ALTER TABLE devices DROP COLUMN binding;
