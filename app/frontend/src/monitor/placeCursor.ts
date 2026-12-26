import { content } from "../pointer/content";
import type { Bridge, Landing } from "../sessionTypes";

import { inset } from "./inset";

function destination(
	video: HTMLCanvasElement,
	target: Pick<Landing, "x" | "y">,
) {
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

export function placeCursor(
	video: HTMLCanvasElement,
	{ target, bridge }: { target: Landing; bridge?: Bridge },
) {
	const point = destination(video, target);

	if (!target.trusted || !point || !bridge) {
		return;
	}

	if (target.placed?.x === point.x && target.placed.y === point.y) {
		return;
	}

	bridge.postMessage(`sandwich:cursor:${JSON.stringify(point)}`);
	target.placed = point;
}
