import { displacement } from "../pointer/displacement";
import { locked } from "../pointer/locked";
import { position as coordinates } from "../pointer/position";
import { relative } from "../pointer/relative";
import { relativeMode } from "../pointer/relativeMode";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Point } from "../sessionTypes";
import { placeCursor } from "./placeCursor";

type Motion = Pick<Services, "video" | "transmit"> & {
	position: Point | undefined;
	payload: Point & { relative?: boolean };
};

function send(
	session: Session,
	{ video, transmit, position, payload }: Motion,
) {
	if (position) {
		session.position = position;
	}

	if (position && session.cursorSync && !session.consent && session.enabled) {
		session.moveId = (session.moveId ?? 0) + 1;
		placeCursor(video, position);
		transmit("move", { ...payload, motion: session.moveId });
	} else {
		transmit("move", payload);
	}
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
		send(session, { video, transmit, position, payload: position });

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

	send(session, { video, transmit, position, payload: delta });
}
