-- +goose Up
CREATE TABLE devices (
  id TEXT PRIMARY KEY CHECK(length(id) = 9),
  public_key BLOB NOT NULL UNIQUE CHECK(length(public_key) = 32)
);

-- +goose Down
DROP TABLE devices;
