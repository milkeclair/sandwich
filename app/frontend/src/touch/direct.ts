import { position } from "../pointer/position";
import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { Point } from "../sessionTypes";

export function direct(
	options: Pick<Services, "video" | "transmit">,
	gesture: {
		press: { start?: Point; dragging?: boolean };
		session: Pick<Session, "position">;
		event: PointerEvent;
	},
) {
	const { press, session, event } = gesture;
	const { video, transmit } = options;

	if (!press.start) {
		return;
	}

	if (!press.dragging) {
		transmit("move", press.start);
		transmit("button", { ...press.start, code: "left", down: true });
		session.position = press.start;
		press.dragging = true;
	}

	const next = position(video, event);

	if (next) {
		session.position = next;
		transmit("move", next);
	}
}
