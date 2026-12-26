import { sendPreview } from "./sendPreview";
export function cancelPreview(session, { shouldNotify = true } = {}) {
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
