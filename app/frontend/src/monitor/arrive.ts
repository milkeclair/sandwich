import { content } from "../pointer/content";
import type { Session } from "../sessionState";
import type { Bridge, Side } from "../sessionTypes";

import { inset } from "./inset";
import { placeCursor } from "./placeCursor";

const maximum = 65535;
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

	const box = content(video);

	if (target.side) {
		session.returnEdge = {
			side: opposite[target.side],
			until: performance.now() + cooldownMs,
			moved: false,
		};
	}

	const x = Math.round(
		(box && target.side ? inward(target.x, box.width) : target.x) * maximum,
	);
	const y = Math.round(
		(box && target.side ? inward(target.y, box.height) : target.y) * maximum,
	);
	session.position = { x, y };
	session.channel.send(
		JSON.stringify({ kind: "move", generation: session.generation, x, y }),
	);
	placeCursor(video, { target, bridge });
}

function inward(ratio: number, length: number) {
	const center = 0.5;
	const distance = Math.min(inset / length, center);

	return Math.min(1 - distance, Math.max(distance, ratio));
}
