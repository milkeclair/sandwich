import { previewStats } from "./previewStats";
export function recordSwitch(session) {
	if (session.switchStart !== undefined) {
		const stats = previewStats(session);
		stats.inputMs = performance.now() - session.switchStart;
		session.switchStart = undefined;
	}
}
