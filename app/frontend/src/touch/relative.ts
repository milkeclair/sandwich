import type { Point } from "../sessionTypes";
import type { Lens, View } from "./constrain";

const bound = 65535;
function coordinate(value: number) {
	return Math.round(Math.min(bound, Math.max(0, value)));
}

export function relative(
	frame: { view: View; lens: Lens },
	motion: { at: Point; delta: Point },
) {
	const { view, lens } = frame;
	const { at, delta } = motion;

	return {
		x: coordinate(at.x + (delta.x * bound) / (view.image.x * lens.zoom)),
		y: coordinate(at.y + (delta.y * bound) / (view.image.y * lens.zoom)),
	};
}
