import type { Point } from "../sessionTypes";
import type { Lens, View } from "./constrain";

const bound = 65535;
const half = 0.5;
export function offset(position: Point, frame: { view: View; lens: Lens }) {
	const { view, lens } = frame;

	return {
		x:
			view.width * half +
			lens.x +
			(position.x / bound - half) * view.image.x * lens.zoom,
		y:
			view.height * half +
			lens.y +
			(position.y / bound - half) * view.image.y * lens.zoom,
	};
}
