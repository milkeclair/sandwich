UPDATE devices SET screen = ?
WHERE id = ? AND public_key = ? AND binding = ? AND automatic = 1;
