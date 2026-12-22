UPDATE devices SET automatic = ?1, screen = CASE WHEN ?1 THEN screen END WHERE id = ? AND public_key = ? AND binding = ?;
