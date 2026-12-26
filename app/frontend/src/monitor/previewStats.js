export function previewStats(session) {
	session.preloads ??= { requests: 0, hits: 0, bytes: 0 };

	return session.preloads;
}
