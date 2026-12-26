import type { Session } from "../sessionState";
import type { Preview } from "../sessionTypes";

export function sendPreview(
	session: Pick<Session, "channel">,
	{
		kind,
		item,
	}: { kind: string; item: Pick<Preview, "generation" | "screen" | "id"> },
) {
	const wire = session.channel;

	if (wire?.readyState !== "open" || wire.bufferedAmount > 0) {
		return false;
	}

	try {
		wire.send(
			JSON.stringify({
				kind,
				screen: item.screen,
				generation: item.generation,
				previewId: item.id,
			}),
		);

		return true;
	} catch {
		return false;
	}
}
