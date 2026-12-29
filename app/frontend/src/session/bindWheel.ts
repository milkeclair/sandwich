import { cancelMove } from "../pointer/cancelMove";
import { relativeMode } from "../pointer/relativeMode";
import { scroll } from "../pointer/scroll";
import type { Controls, Services } from "../sessionActions";
import type { Connection } from "../sessionState";

type WheelControls = {
	video: HTMLCanvasElement;
	stale: Controls["stale"];
	controlling: Controls["controlling"];
	transmit: Services["transmit"];
	move: (event: MouseEvent, mode?: { isWheel: boolean }) => boolean;
	platform?: Services["platform"];
};
type BindWheelOptions = Readonly<WheelControls>;

export function bindWheel(
	connection: Pick<Connection, "current">,
	{ video, stale, controlling, transmit, move, platform }: BindWheelOptions,
) {
	video.onwheel = (event) => {
		if (stale(event) || !controlling(event)) {
			return;
		}

		event.preventDefault();

		if (!event.deltaY || !connection.current) {
			return;
		}

		// ホイールはホストの現在位置に届く。描画待ちの移動に追い越されないようにする。

		cancelMove(connection.current);

		if (!move(event, { isWheel: true }) || !controlling()) {
			return;
		}

		const change = scroll(connection.current, { event, platform });

		if (change) {
			transmit(
				"wheel",
				relativeMode(video, connection.current)
					? { ...change, relative: true }
					: change,
			);
		}
	};
}
