import type { Session } from "../sessionState";
import type { Bridge, Side } from "../sessionTypes";

import { placeCursor } from "./placeCursor";

const center = 32768;
const cooldownMs = 300;
const opposite: Record<Side, Side> = {
	left: "right",
	right: "left",
	top: "bottom",
	bottom: "top",
};

export function arrive(
	session: Pick<
		Session,
		| "landing"
		| "inside"
		| "screen"
		| "channel"
		| "generation"
		| "position"
		| "returnEdge"
	>,
	{ video, bridge }: { video: HTMLCanvasElement; bridge?: Bridge },
) {
	const target = session.landing;
	session.landing = undefined;
	session.inside = undefined;

	if (
		!session.channel ||
		!target ||
		target.screen !== session.screen ||
		!document.hasFocus()
	) {
		return;
	}

	session.returnEdge = {
		side: opposite[target.side],
		until: performance.now() + cooldownMs,
		moved: false,
	};
	session.position = { x: center, y: center };
	session.channel.send(
		JSON.stringify({
			kind: "move",
			generation: session.generation,
			...session.position,
		}),
	);
	placeCursor(video, { target, bridge });
}
