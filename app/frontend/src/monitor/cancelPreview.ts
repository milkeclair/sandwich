import type { Session } from "../sessionState";

import { sendPreview } from "./sendPreview";
export function cancelPreview(
	session: Pick<Session, "channel" | "preview"> | undefined | null,
	{ shouldNotify = true } = {},
) {
	const item = session?.preview;

	if (!item) {
		return;
	}

	session.preview = undefined;
	clearTimeout(item.timer);
	item.bitmap?.close();

	if (shouldNotify && !item.received) {
		sendPreview(session, { kind: "discard", item });
	}
}
