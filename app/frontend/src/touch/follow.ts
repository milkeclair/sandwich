import type { Point } from "../sessionTypes";
import type { Lens, View } from "./constrain";
import { constrain } from "./constrain";
import { offset } from "./offset";

const half = 0.5;
function clamp(value: number, limit: number) {
	return Math.max(-limit, Math.min(limit, value));
}

export function follow(frame: { view: View; lens: Lens }, at: Point) {
	const { view, lens } = frame;
	const point = offset(at, frame);
	const margin = 20;
	const dx = point.x - view.width * half;
	const dy = point.y - view.height * half;

	return constrain(view, {
		zoom: lens.zoom,
		x: lens.x + clamp(dx, Math.max(0, view.width * half - margin)) - dx,
		y: lens.y + clamp(dy, Math.max(0, view.height * half - margin)) - dy,
	});
}
