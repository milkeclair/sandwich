SELECT EXISTS (
    SELECT 1 FROM identity
    WHERE id = 1 AND sealed IS ? AND receiver = 1
) AND EXISTS (
    SELECT 1 FROM devices WHERE recovery = 1 AND automatic = 1 AND length(binding) = 64
);
