import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { bindTouch } from "../touch/bindTouch";

import { query } from "./query";
import { statusText } from "./status";

type BindViewportOptions = {
	video: HTMLCanvasElement;
	zoom: Services["zoom"];
	transmit: Services["transmit"];
	finish: Services["finish"];
};

export function bindViewport(
	connection: Pick<Connection, "current">,
	{ video, zoom, transmit, finish }: BindViewportOptions,
) {
	const touch = window.sandwichAndroid
		? bindTouch(connection, { video, zoom, transmit })
		: undefined;
	const tools = query("#tools");
	tools.ontoggle = () => {
		if (!tools.open && !video.hidden) {
			video.focus({ preventScroll: true });
		}
	};
	function scale() {
		if (touch) {
			return touch();
		}

		const fit = zoom.value === "100";
		video.style.setProperty("--zoom", fit ? "" : `${zoom.value}%`);
		video.style.setProperty("--height", fit ? "" : "auto");
		video.parentElement?.scrollTo(0, 0);
	}
	zoom.onchange = () => {
		transmit("reset");
		scale();
		video.focus({ preventScroll: true });
	};
	query("#full").onclick = async () => {
		try {
			if (document.fullscreenElement) {
				await document.exitFullscreen();
			} else {
				await query("#stage").requestFullscreen();
			}
		} catch {
			statusText("全画面表示に対応していません。");
		}

		video.focus();
	};
	bindVisibility(connection, { transmit, finish });

	return scale;
}

function bindVisibility(
	connection: Pick<Connection, "current">,
	{
		transmit,
		finish,
	}: { transmit: Services["transmit"]; finish: Services["finish"] },
) {
	document.addEventListener("visibilitychange", () => {
		if (!window.sandwichAndroid || !connection.current) {
			return;
		}

		if (connection.current.login) {
			if (!document.hidden && connection.current.challenge) {
				const challenge = connection.current.challenge;
				delete connection.current.challenge;
				connection.current.ws?.events.onmessage?.(challenge);
			}

			return;
		}

		if (document.hidden && connection.current.role === "viewer") {
			transmit("reset");
			finish("バックグラウンドに移動したため切断しました。");
		}
	});
	window.addEventListener("pagehide", () =>
		finish("接続を終了しました。", { pause: true }),
	);
}
