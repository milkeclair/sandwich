import { locked } from "../pointer/locked";
import { position as coordinates } from "../pointer/position";
import { relative } from "../pointer/relative";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { placeCursor } from "./placeCursor";

function predicts(
	session: Pick<Session, "enabled" | "consent" | "cursorSync">,
) {
	return session.cursorSync && !session.consent && session.enabled;
}

export function movement(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
	}: { video: HTMLCanvasElement; transmit: Services["transmit"] },
) {
	return function move(
		event: Pick<
			MouseEvent,
			"type" | "movementX" | "movementY" | "clientX" | "clientY"
		>,
		{ isWheel = false } = {},
	) {
		const position = locked(video)
			? relative(video, { event, origin: connection.current?.position })
			: coordinates(video, event);

		const session = connection.current;

		if (!position || session?.generation === undefined) {
			return false;
		}

		const last = session.wheel;

		if (
			isWheel &&
			last?.generation === session.generation &&
			last.x === position.x &&
			last.y === position.y
		) {
			return true;
		}

		session.wheel = isWheel
			? { ...position, generation: session.generation }
			: undefined;
		session.position = position;

		if (predicts(session)) {
			session.moveId = (session.moveId ?? 0) + 1;
			placeCursor(video, position);
			transmit("move", { ...position, motion: session.moveId });
		} else {
			transmit("move", position);
		}

		return true;
	};
}
