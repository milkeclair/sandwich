import { position as coordinates } from "../pointer/position";
import { relative } from "../pointer/relative";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";

export function movement(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
	}: { video: HTMLCanvasElement; transmit: Services["transmit"] },
) {
	return function move(event: MouseEvent, { isWheel = false } = {}) {
		const position =
			document.pointerLockElement === video
				? relative(video, { event, origin: connection.current?.position })
				: coordinates(video, event);

		if (!position) {
			return false;
		}

		const session = connection.current;

		if (!session || session.generation === undefined) {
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
		transmit("move", position);

		return true;
	};
}
