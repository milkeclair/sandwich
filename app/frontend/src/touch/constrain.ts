import type { Point } from "../sessionTypes";

export type View = { width: number; height: number; image: Point };
export type Lens = { zoom: number; x: number; y: number };

const half = 0.5;

function clamp(value: number, limit: number) {
	return Math.max(-limit, Math.min(limit, value));
}

export function constrain(view: View, lens: Lens) {
	const x = Math.max(0, (view.image.x * lens.zoom - view.width) * half);
	const y = Math.max(0, (view.image.y * lens.zoom - view.height) * half);

	return { zoom: lens.zoom, x: clamp(lens.x, x), y: clamp(lens.y, y) };
}
