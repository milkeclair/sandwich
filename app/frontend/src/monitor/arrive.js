import { content } from "../pointer/content.mjs";

const maximum = 65535;
const inset = 5;

function destination(video, target) {
	const viewport = video.parentElement;

	if (
		viewport &&
		(viewport.scrollWidth > viewport.clientWidth ||
			viewport.scrollHeight > viewport.clientHeight)
	) {
		viewport.scrollTo(
			target.x * video.clientWidth - viewport.clientWidth / 2,
			target.y * video.clientHeight - viewport.clientHeight / 2,
		);
	}

	const box = content(video);

	if (!box) {
		return;
	}

	const x =
		box.left +
		Math.min(box.width - inset, Math.max(inset, target.x * box.width));
	const y =
		box.top +
		Math.min(box.height - inset, Math.max(inset, target.y * box.height));

	if (x > 0 && x < window.innerWidth && y > 0 && y < window.innerHeight) {
		return { x: x / window.innerWidth, y: y / window.innerHeight };
	}
}

export function arrive(session, { video, bridge }) {
	const target = session.landing;
	session.landing = undefined;
	session.inside = undefined;

	if (!target || target.screen !== session.screen || !document.hasFocus()) {
		return;
	}

	const x = Math.round(target.x * maximum);
	const y = Math.round(target.y * maximum);
	session.position = { x, y };
	session.channel.send(
		JSON.stringify({ kind: "move", generation: session.generation, x, y }),
	);
	const point = destination(video, target);

	if (target.trusted && point && bridge) {
		bridge.postMessage(`sandwich:cursor:${JSON.stringify(point)}`);
	}
}
