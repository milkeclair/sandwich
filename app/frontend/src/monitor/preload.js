import { cancelPreview } from "./cancelPreview";
import { maxAgeMs } from "./previewAge";
import { previewStats } from "./previewStats";
import { sendPreview } from "./sendPreview";
export function preload(session, screen) {
	if (
		!session?.enabled ||
		session.role !== "viewer" ||
		session.header?.preview !== true ||
		session.screen === screen ||
		document.hidden
	) {
		return;
	}

	if (session.preview?.screen === screen) {
		return;
	}

	cancelPreview(session);
	const id = (session.previewSequence ?? 0) + 1;
	const item = {
		id,
		screen,
		generation: session.generation,
		started: performance.now(),
	};

	if (!sendPreview(session, { kind: "preview", item })) {
		return;
	}

	session.previewSequence = id;
	session.preview = item;
	const stats = previewStats(session);
	stats.requests++;
	item.timer = setTimeout(() => {
		if (session.preview === item) {
			cancelPreview(session);
		}
	}, maxAgeMs);
}
