import { content } from "../pointer/content";
import type { Bridge, Landing } from "../sessionTypes";

function destination(video: HTMLCanvasElement) {
	const viewport = video.parentElement;

	if (
		viewport &&
		(viewport.scrollWidth > viewport.clientWidth ||
			viewport.scrollHeight > viewport.clientHeight)
	) {
		viewport.scrollTo(
			(video.clientWidth - viewport.clientWidth) / 2,
			(video.clientHeight - viewport.clientHeight) / 2,
		);
	}

	const box = content(video);

	if (!box) {
		return;
	}

	const x = box.left + box.width / 2;
	const y = box.top + box.height / 2;

	if (x > 0 && x < window.innerWidth && y > 0 && y < window.innerHeight) {
		return { x: x / window.innerWidth, y: y / window.innerHeight };
	}
}

export function placeCursor(
	video: HTMLCanvasElement,
	{ target, bridge }: { target: Landing; bridge?: Bridge },
) {
	const point = destination(video);

	if (!target.trusted || !point || !bridge) {
		return;
	}

	if (target.placed?.x === point.x && target.placed.y === point.y) {
		return;
	}

	bridge.postMessage(`sandwich:cursor:${JSON.stringify(point)}`);
	target.placed = point;
}
