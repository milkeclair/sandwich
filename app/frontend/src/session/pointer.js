import { cancelMove } from "../pointer/cancelMove.mjs";
import { position as coordinates } from "../pointer/position.mjs";
import { queueMove } from "../pointer/queueMove.mjs";
import { released } from "../pointer/released.mjs";
import { scroll } from "../pointer/scroll";

export function bindPointer(connection, controls) {
	const move = movement(connection, controls);
	const endDrag = release(connection, { ...controls, move });
	bindMotion(connection, { ...controls, move, endDrag });
	bindPress(connection, { ...controls, move });
	bindRelease(connection, { ...controls, endDrag });
	bindWheel(connection, { ...controls, move });
}

function movement(connection, { video, transmit }) {
	return function move(event, { isWheel = false } = {}) {
		const position = coordinates(video, event);

		if (!position) {
			return false;
		}

		const session = connection.current;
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
		transmit("move", position);

		return true;
	};
}

function release(connection, { stale, controlling, move, transmit }) {
	return function endDrag(event) {
		if (
			stale(event) ||
			!controlling() ||
			connection.current.drag?.id !== event.pointerId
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
			...connection.current.position,
			code,
			down: false,
		});
	};
}

function bindMotion(connection, { video, stale, controlling, move, endDrag }) {
	video.onpointermove = (event) => {
		if (stale(event) || !controlling(event)) {
			return;
		}

		const session = connection.current;

		if (session.drag && session.drag.id !== event.pointerId) {
			return;
		}

		if (released(session.drag, event)) {
			return endDrag(event);
		}

		queueMove(session, {
			event,
			send(latest) {
				if (connection.current === session && controlling()) {
					move(latest);
				}
			},
		});
	};
}

function bindPress(connection, { video, stale, controlling, move, transmit }) {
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

		video.setPointerCapture(event.pointerId);
		const code = event.button === 2 ? "right" : "left";
		connection.current.drag = { id: event.pointerId, code };
		transmit("button", { ...connection.current.position, code, down: true });
	};
}

function bindRelease(
	connection,
	{ video, stale, controlling, transmit, endDrag },
) {
	video.onpointerup = endDrag;
	video.onlostpointercapture = (event) => {
		if (!stale(event) && connection.current?.drag?.id === event.pointerId) {
			transmit("reset");
		}
	};
	video.onpointercancel = (event) => {
		if (!stale(event)) {
			transmit("reset");
		}
	};
	video.oncontextmenu = (event) => {
		if (controlling()) {
			event.preventDefault();
		}
	};
}

function bindWheel(
	connection,
	{ video, stale, controlling, transmit, move, platform },
) {
	video.onwheel = (event) => {
		if (stale(event) || !controlling(event)) {
			return;
		}

		event.preventDefault();

		if (!event.deltaY) {
			return;
		}
		// ホイールはホストの現在位置に届く。描画待ちの移動に追い越されないようにする。

		cancelMove(connection.current);

		if (!move(event, { isWheel: true }) || !controlling()) {
			return;
		}

		const change = scroll(connection.current, { event, platform });

		if (change) {
			transmit("wheel", change);
		}
	};
}
