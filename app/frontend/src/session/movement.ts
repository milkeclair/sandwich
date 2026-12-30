import { displacement } from "../pointer/displacement";
import { locked } from "../pointer/locked";
import { position as coordinates } from "../pointer/position";
import { relative } from "../pointer/relative";
import { relativeMode } from "../pointer/relativeMode";
import { sendMotion } from "../pointer/sendMotion";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Point } from "../sessionTypes";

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
		const session = connection.current;

		if (session?.generation === undefined) {
			return false;
		}

		if (relativeMode(video, session)) {
			sendDelta(session, { event, video, transmit });

			return true;
		}

		const position = locked(video)
			? relative(video, { event, origin: session.position })
			: coordinates(video, event);

		if (!position) {
			return false;
		}

		if (isWheel && repeated(session, position)) {
			return true;
		}

		session.wheel = isWheel
			? { ...position, generation: session.generation }
			: undefined;
		sendMotion(session, { video, transmit, position, payload: position });

		return true;
	};
}

function repeated(
	session: Pick<Session, "wheel" | "generation">,
	position: Point,
) {
	const last = session.wheel;

	return (
		last &&
		last.generation === session.generation &&
		last.x === position.x &&
		last.y === position.y
	);
}

type DeltaOptions = Pick<Services, "video" | "transmit"> & {
	event: Pick<MouseEvent, "type" | "movementX" | "movementY">;
};

function sendDelta(session: Session, { event, video, transmit }: DeltaOptions) {
	if (
		event.type === "wheel" &&
		session.generation !== undefined &&
		session.wheel?.generation !== session.generation
	) {
		session.wheel = { x: 0, y: 0, generation: session.generation };
	}

	if (event.type !== "pointermove") {
		return;
	}

	const delta = displacement(session, event);

	if (!delta) {
		return;
	}

	// 正規化した座標は手元の予測表示にだけ使う。送信量は画面端でも変えない。
	const position = relative(video, { event, origin: session.position });

	sendMotion(session, { video, transmit, position, payload: delta });
}
