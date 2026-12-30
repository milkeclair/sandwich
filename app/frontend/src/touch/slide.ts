import { sendMotion } from "../pointer/sendMotion";
import type { Services } from "../sessionActions";
import type { Point } from "../sessionTypes";
import { relative } from "./relative";
import type { surface } from "./surface";

const center = 32768;
type Options = {
	video: HTMLCanvasElement;
	view: Pick<
		NonNullable<ReturnType<typeof surface>>["actions"],
		"geometry" | "focus"
	>;
	transmit: Services["transmit"];
};
type Press = { origin: Point; last: Point; moving?: boolean };
type Target = Parameters<typeof sendMotion>[0];
export function slide(
	{ video, view, transmit }: Options,
	gesture: { press: Press; session: Target; point: Point },
) {
	const { press, session, point } = gesture;
	const from = press.moving ? press.last : press.origin;
	const delta = { x: point.x - from.x, y: point.y - from.y };

	if (!delta.x && !delta.y) {
		return;
	}

	const at = session.position ?? { x: center, y: center };
	const next = relative(view.geometry(), { at, delta });
	view.focus(next);
	sendMotion(session, { video, transmit, position: next, payload: next });
}
