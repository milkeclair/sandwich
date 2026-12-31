import { cancelMove } from "../pointer/cancelMove";
import { countMove } from "../pointer/countMove";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";

import { bindKeys } from "./keys";
import { bindPointer } from "./pointer";

const maxBuffered = 65536;

const tabKeys = new Set([
	"ArrowLeft",
	"ArrowRight",
	"Home",
	"End",
	"Enter",
	" ",
	"Tab",
	"Escape",
]);

function resumeInput(event: Event | undefined) {
	if (!event || !document.hasFocus() || document.hidden) {
		return false;
	}

	// 前の画面で始まった長押しやタブ移動のキー解放でフォーカスを奪わない。
	if (event.type === "keyup" || ("repeat" in event && event.repeat)) {
		return false;
	}

	const active = document.activeElement;

	if (active === document.body) {
		return true;
	}

	if (!active?.matches('#monitor [aria-selected="true"]')) {
		return false;
	}

	return (
		event.type !== "keydown" ||
		!(event instanceof KeyboardEvent && tabKeys.has(event.key))
	);
}

export function bindInput(
	connection: Pick<Connection, "current">,
	{
		video,
		finish,
		platform = "",
	}: {
		video: HTMLCanvasElement;
		finish: Services["finish"];
		platform?: Services["platform"];
	},
) {
	function stale(event: Event) {
		return event.timeStamp <= (connection.current?.inputSince ?? -1);
	}

	function transmit(kind: string, props = {}) {
		if (kind === "reset" && connection.current) {
			cancelMove(connection.current);
			connection.current.fraction = undefined;
			connection.current.inside = undefined;
			connection.current.keys?.clear();
			connection.current.drag = undefined;
			connection.current.wheel = undefined;
		}

		if (
			!connection.current?.enabled ||
			connection.current.role !== "viewer" ||
			connection.current.channel?.readyState !== "open"
		) {
			if (kind === "move") {
				countMove(connection.current, "moveNoChannel");
			}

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

		if (kind === "move") {
			countMove(connection.current, "moveSent");
		}
	}

	function controlling(event: Event | undefined) {
		if (!connection.current?.enabled || connection.current.role !== "viewer") {
			return false;
		}

		// WebViewが描画後にモニター選択へフォーカスを戻すことがある。
		if (document.activeElement !== video && resumeInput(event)) {
			video.focus({ preventScroll: true });
		}

		return document.activeElement === video;
	}
	const controls = { video, stale, controlling, transmit };
	bindKeys(connection, { ...controls, platform });
	bindPointer(connection, { ...controls, platform });

	return transmit;
}
