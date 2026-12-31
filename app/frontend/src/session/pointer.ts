import { cancelMove } from "../pointer/cancelMove";
import { locked } from "../pointer/locked";
import { relativeMode } from "../pointer/relativeMode";
import type { Controls, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { bindMotion } from "./bindMotion";
import { bindWheel } from "./bindWheel";
import { movement } from "./movement";

type ButtonOptions = {
	video: HTMLCanvasElement;
	stale: Controls["stale"];
	controlling: Controls["controlling"];
	move: (event: MouseEvent, mode?: { isWheel: boolean }) => boolean;
	transmit: Services["transmit"];
};

type BindReleaseOptions = {
	video: HTMLCanvasElement;
	stale: Controls["stale"];
	controlling: Controls["controlling"];
	transmit: Services["transmit"];
	endDrag: (event: PointerEvent) => void;
};

export function bindPointer(
	connection: Pick<Connection, "current">,
	controls: Controls,
) {
	const move = movement(connection, controls);
	const endDrag = release(connection, { ...controls, move });
	bindMotion(connection, { ...controls, move, endDrag });
	bindPress(connection, { ...controls, move });
	bindRelease(connection, { ...controls, endDrag });
	bindWheel(connection, { ...controls, move });
}

function target(video: HTMLCanvasElement, session: Session) {
	return relativeMode(video, session) ? { relative: true } : session.position;
}

function release(
	connection: Pick<Connection, "current">,
	{ video, stale, controlling, move, transmit }: ButtonOptions,
) {
	return function endDrag(event: PointerEvent) {
		if (
			stale(event) ||
			!controlling() ||
			connection.current?.drag?.id !== event.pointerId
		) {
			return;
		}

		const { code } = connection.current.drag;
		connection.current.drag = undefined;
		// 短いスワイプは描画予約より先に終わるため、指を離した位置をここで確定する。
		cancelMove(connection.current);
		move(event);

		if (!controlling()) {
			return;
		}

		transmit("button", {
			...target(video, connection.current),
			code,
			down: false,
		});
	};
}

function bindPress(
	connection: Pick<Connection, "current">,
	{ video, stale, controlling, move, transmit }: ButtonOptions,
) {
	video.onpointerdown = (event) => {
		if (
			stale(event) ||
			!connection.current?.enabled ||
			connection.current.role !== "viewer" ||
			connection.current.drag ||
			![0, 2].includes(event.button)
		) {
			return;
		}

		event.preventDefault();
		video.focus();
		cancelMove(connection.current);

		if (!move(event) || !controlling()) {
			return;
		}

		if (!locked(video)) {
			video.setPointerCapture(event.pointerId);
		}

		const code = event.button === 2 ? "right" : "left";
		connection.current.drag = { id: event.pointerId, code };
		transmit("button", {
			...target(video, connection.current),
			code,
			down: true,
		});
	};
}

function bindRelease(
	connection: Pick<Connection, "current">,
	{ video, stale, controlling, transmit, endDrag }: BindReleaseOptions,
) {
	video.onpointerup = endDrag;
	function cancel(event: PointerEvent) {
		if (!stale(event) && connection.current?.drag?.id === event.pointerId) {
			transmit("reset");
		}
	}
	video.onlostpointercapture = cancel;
	video.onpointercancel = cancel;
	video.oncontextmenu = (event) => {
		if (controlling()) {
			event.preventDefault();
		}
	};
}
