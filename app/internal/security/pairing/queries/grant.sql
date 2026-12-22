UPDATE devices SET recovery = 1
WHERE id = ? AND public_key = ? AND binding = ? AND automatic = 1 AND recovery = 0;
