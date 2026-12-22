SELECT EXISTS (
    SELECT 1 FROM devices WHERE recovery = 1 AND automatic = 1 AND length(binding) = 64
);
