import type { Point } from "../sessionTypes";

export type Contacts = Map<number, Point>;
const half = 0.5;

function pair(touches: Contacts) {
	const [first, second] = Array.from(touches.values());

	return {
		center: { x: (first.x + second.x) * half, y: (first.y + second.y) * half },
		distance: Math.hypot(first.x - second.x, first.y - second.y),
	};
}

export function contact(
	touches: Contacts,
	event: { id: number; point: Point },
) {
	const before = pair(touches);
	touches.set(event.id, event.point);
	const after = pair(touches);

	return {
		from: before.center,
		to: after.center,
		ratio:
			before.distance && after.distance ? after.distance / before.distance : 1,
	};
}
