INSERT INTO devices(id, public_key, binding) VALUES (?, ?, ?)
ON CONFLICT(id) DO UPDATE SET binding = excluded.binding, automatic = 0, screen = NULL
WHERE devices.public_key = excluded.public_key AND devices.binding <> excluded.binding;
