-- +goose Up
ALTER TABLE devices ADD COLUMN recovery INTEGER NOT NULL DEFAULT 0 CHECK(recovery IN (0, 1));

-- 通常の自動許可を戻しても、導入時の許可を復活させない。
-- +goose StatementBegin
CREATE TRIGGER forget_recovery AFTER UPDATE OF automatic, binding, public_key ON devices
WHEN OLD.recovery = 1 AND (NEW.automatic = 0 OR OLD.binding <> NEW.binding OR OLD.public_key <> NEW.public_key)
BEGIN
    UPDATE devices SET recovery = 0 WHERE id = NEW.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER stop_recovery AFTER UPDATE OF receiver, sealed ON identity
WHEN NEW.receiver = 0 OR OLD.sealed IS NOT NEW.sealed
BEGIN
    UPDATE devices SET recovery = 0 WHERE recovery = 1;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER stop_recovery;
DROP TRIGGER forget_recovery;
ALTER TABLE devices DROP COLUMN recovery;
