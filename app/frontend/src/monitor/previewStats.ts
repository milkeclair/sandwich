import type { Session } from "../sessionState";

export function previewStats(session: Pick<Session, "preloads">) {
	session.preloads ??= { requests: 0, hits: 0, bytes: 0 };

	return session.preloads;
}
