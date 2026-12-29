import type { Point } from "../sessionTypes";
import { content } from "./content";

const maximum = 65535;
const center = 32768;
function coordinate(
	value: number,
	{ delta, length }: { delta: number; length: number },
) {
	return Math.min(
		maximum,
		Math.max(0, Math.round(value + (delta * maximum) / length)),
	);
}

export function relative(
	video: HTMLCanvasElement,
	{
		event,
		origin,
	}: {
		event: Pick<MouseEvent, "type" | "movementX" | "movementY">;
		origin: Point | undefined;
	},
) {
	const box = content(video);

	if (!box) {
		return;
	}

	const moving = event.type === "pointermove";

	return {
		x: coordinate(origin?.x ?? center, {
			delta: moving ? event.movementX : 0,
			length: box.width,
		}),
		y: coordinate(origin?.y ?? center, {
			delta: moving ? event.movementY : 0,
			length: box.height,
		}),
	};
}
