import type { Point } from "../sessionTypes";
import type { Lens, View } from "./constrain";
import { constrain } from "./constrain";

const maximum = 4;
const minimum = 0.75;
type Pinch = { from: Point; to: Point; ratio: number };
export function pinch(input: { view: View; lens: Lens }, change: Pinch) {
	const { view, lens } = input;
	const zoom = Math.min(maximum, Math.max(minimum, lens.zoom * change.ratio));
	const ratio = zoom / lens.zoom;

	return constrain(view, {
		zoom,
		x: change.to.x - (change.from.x - lens.x) * ratio,
		y: change.to.y - (change.from.y - lens.y) * ratio,
	});
}
