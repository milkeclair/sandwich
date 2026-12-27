import type { Session } from "../sessionState";

import { previewStats } from "./previewStats";
export function recordSwitch(
	session: Pick<Session, "preloads" | "switchStart">,
) {
	if (session.switchStart !== undefined) {
		const stats = previewStats(session);
		stats.inputMs = performance.now() - session.switchStart;
		session.switchStart = undefined;
	}
}
