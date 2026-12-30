import { position } from "../pointer/position";
import { sendMotion } from "../pointer/sendMotion";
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
		sendMotion(session, {
			video,
			transmit,
			position: press.start,
			payload: press.start,
		});
		transmit("button", { ...press.start, code: "left", down: true });
		press.dragging = true;
	}

	const next = position(video, event);

	if (next) {
		sendMotion(session, { video, transmit, position: next, payload: next });
	}
}
