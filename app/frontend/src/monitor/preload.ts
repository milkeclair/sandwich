import type { Session } from "../sessionState";
import type { Preview } from "../sessionTypes";

import { cancelPreview } from "./cancelPreview";
import { maxAgeMs } from "./previewAge";
import { previewStats } from "./previewStats";
import { sendPreview } from "./sendPreview";
export function preload(
	session: Pick<
		Session,
		| "enabled"
		| "generation"
		| "screen"
		| "header"
		| "role"
		| "preview"
		| "previewSequence"
		| "preloads"
		| "channel"
	>,
	screen: number,
) {
	if (
		!session?.enabled ||
		session.generation === undefined ||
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
	const item: Preview = {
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
