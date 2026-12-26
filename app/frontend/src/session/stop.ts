import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import type { Bridge } from "../sessionTypes";

import { query } from "./query";

const cancellationMs = 15000;

function receiving({
	current,
	opening,
}: Pick<Connection, "current" | "opening">) {
	return (
		current?.waiting ||
		(!current?.device && !current?.resume && current?.role === "host") ||
		(opening?.role === "host" && !opening.resume)
	);
}

export function bindStop(
	connection: Pick<
		Connection,
		"cancelled" | "current" | "listening" | "opening" | "pendingRetry"
	>,
	{
		token,
		bridge,
		finish,
	}: { token: string; bridge: Bridge; finish: Services["finish"] },
) {
	function stopSession() {
		if (
			!connection.current &&
			!connection.opening &&
			!connection.pendingRetry
		) {
			return;
		}

		if (
			connection.current?.role === "viewer" &&
			connection.current.device &&
			!connection.current.peer
		) {
			connection.cancelled = {
				...connection.current.device,
				until: performance.now() + cancellationMs,
			};
		}

		if (receiving(connection)) {
			connection.listening = false;
			bridge?.postMessage("sandwich:stopListening");

			return finish("受信を停止しました。");
		}

		finish("切断しました。");
	}
	query("#end").onclick = stopSession;
	query("#leave").onclick = stopSession;

	if (token) {
		window.stopSession = stopSession;
		window.listeningStopped = () => {
			connection.listening = false;

			if (
				connection.current?.role === "host" ||
				connection.opening?.role === "host" ||
				connection.pendingRetry?.role === "host"
			) {
				finish("受信を停止しました。", { pause: true });
			}
		};
	}
}
