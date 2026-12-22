SELECT EXISTS (
    SELECT 1 FROM identity
    WHERE id = 1 AND sealed IS ? AND receiver = 1
) AND EXISTS (
    SELECT 1 FROM devices
    WHERE id = ? AND public_key = ? AND binding = ? AND automatic = 1 AND recovery = 1
);
