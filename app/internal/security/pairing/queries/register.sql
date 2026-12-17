INSERT INTO devices(id, public_key) VALUES (?, ?) ON CONFLICT(id) DO NOTHING;
