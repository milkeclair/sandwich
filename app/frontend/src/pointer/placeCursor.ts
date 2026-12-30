import type { Point } from "../sessionTypes";
import { content } from "./content";

const maximum = 65535;

export function placeCursor(video: HTMLCanvasElement, point: Point) {
	const cursor = document.getElementById("hostCursor");
	const viewport = video.parentElement;
	const box = content(video);

	if (!cursor || !viewport || !box) {
		return;
	}

	const rect = viewport.getBoundingClientRect();
	const x =
		box.left -
		rect.left +
		viewport.scrollLeft +
		(point.x / maximum) * box.width;
	const y =
		box.top - rect.top + viewport.scrollTop + (point.y / maximum) * box.height;
	cursor.style.transform = `translate3d(${x}px,${y}px,0)`;
}
