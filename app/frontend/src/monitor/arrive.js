import { content } from "../pointer/content.mjs";
import { inset } from "./inset";
import { placeCursor } from "./placeCursor";

const maximum = 65535;
const cooldownMs = 300;
const opposite = { left: "right", right: "left", top: "bottom", bottom: "top" };

export function arrive(session, { video, bridge }) {
	const target = session.landing;
	session.landing = undefined;
	session.inside = undefined;

	if (!target || target.screen !== session.screen || !document.hasFocus()) {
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

function inward(ratio, length) {
	const center = 0.5;
	const distance = Math.min(inset / length, center);

	return Math.min(1 - distance, Math.max(distance, ratio));
}
