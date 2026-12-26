import { cancelMove } from "../pointer/cancelMove.mjs";
import { bindKeys } from "./keys";
import { bindPointer } from "./pointer";

const maxBuffered = 65536;

export function bindInput(connection, { video, finish }) {
	function stale(event) {
		return event.timeStamp <= connection.current?.inputSince;
	}

	function transmit(kind, props = {}) {
		if (kind === "reset" && connection.current) {
			cancelMove(connection.current);
			connection.current.inside = undefined;
			connection.current.keys?.clear();
			connection.current.drag = undefined;
			connection.current.wheel = undefined;
		}

		if (
			!connection.current?.enabled ||
			connection.current.role !== "viewer" ||
			connection.current.channel.readyState !== "open"
		) {
			return;
		}

		if (connection.current.channel.bufferedAmount > maxBuffered) {
			return finish("操作が遅延したため切断しました。");
		}

		connection.current.channel.send(
			JSON.stringify({
				kind,
				generation: connection.current.generation,
				...props,
			}),
		);
	}

	function controlling() {
		return (
			connection.current?.enabled &&
			connection.current.role === "viewer" &&
			document.activeElement === video
		);
	}
	const controls = { video, stale, controlling, transmit };
	bindKeys(connection, controls);
	bindPointer(connection, controls);

	return transmit;
}
