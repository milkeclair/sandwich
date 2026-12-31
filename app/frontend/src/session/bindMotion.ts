import { countMove } from "../pointer/countMove";
import { locked } from "../pointer/locked";
import { queueMove } from "../pointer/queueMove";
import { released } from "../pointer/released";
import type { Controls } from "../sessionActions";
import type { Connection } from "../sessionState";

type BindMotionOptions = {
	video: HTMLCanvasElement;
	stale: Controls["stale"];
	controlling: Controls["controlling"];
	move: (event: MouseEvent, mode?: { isWheel: boolean }) => boolean;
	endDrag: (event: PointerEvent) => void;
};

export function bindMotion(
	connection: Pick<Connection, "current">,
	{ video, stale, controlling, move, endDrag }: BindMotionOptions,
) {
	document.addEventListener(
		"pointermove",
		() => countMove(connection.current, "moveWindow"),
		{ capture: true },
	);
	function send(event: PointerEvent) {
		if (!move(event)) {
			countMove(connection.current, "moveOutside");
		}
	}

	video.onpointermove = (event) => {
		countMove(connection.current, "moveSeen");

		if (stale(event)) {
			countMove(connection.current, "moveStale");

			return;
		}

		if (!controlling(event)) {
			countMove(connection.current, "moveNoFocus");

			return;
		}

		const session = connection.current;

		if (!session) {
			return;
		}

		if (session.drag && session.drag.id !== event.pointerId) {
			countMove(session, "moveDragDrop");

			return;
		}

		if (released(session.drag, event)) {
			return endDrag(event);
		}

		// 固定中はイベントごとに移動量が届くため、最後の1件だけに間引くと距離が変わる。
		if (locked(video)) {
			send(event);

			return;
		}

		queueMove(session, {
			event,
			send(latest) {
				if (connection.current === session && controlling()) {
					send(latest);
				} else {
					countMove(session, "moveNoFocus");
				}
			},
		});
	};
}
