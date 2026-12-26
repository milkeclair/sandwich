import { cancelMove } from "../pointer/cancelMove.mjs";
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

function resumeInput(event) {
	if (!event || !document.hasFocus() || document.hidden) {
		return false;
	}

	// 前の画面で始まった長押しやタブ移動のキー解放でフォーカスを奪わない。
	if (event.type === "keyup" || event.repeat) {
		return false;
	}

	const active = document.activeElement;

	if (active === document.body) {
		return true;
	}

	if (!active?.matches('#monitor [aria-selected="true"]')) {
		return false;
	}

	return event.type !== "keydown" || !tabKeys.has(event.key);
}

export function bindInput(connection, { video, finish, platform = "" }) {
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

	function controlling(event) {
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
	bindKeys(connection, controls);
	bindPointer(connection, { ...controls, platform });

	return transmit;
}
