import type { Connection } from "../sessionState";

import { cancelPreview } from "./cancelPreview";
import { preload } from "./preload";

export function bindPreview(
	connection: Pick<Connection, "current">,
	{
		monitor,
		video,
		choose,
	}: {
		monitor: HTMLElement;
		video: HTMLCanvasElement;
		choose: (index: number) => void;
	},
) {
	function cancel() {
		cancelPreview(connection.current);
	}

	monitor.onpointerover = (event) => {
		const tab =
			event.target instanceof Element && event.target.closest("button");

		if (
			!tab ||
			tab.disabled ||
			event.pointerType !== "mouse" ||
			event.buttons
		) {
			return;
		}

		const screen = Array.from(monitor.children).indexOf(tab);

		if (screen >= 0 && connection.current) {
			preload(connection.current, screen);
		}
	};
	monitor.onclick = (event) => {
		const tab =
			event.target instanceof Element && event.target.closest("button");

		if (!tab || tab.disabled) {
			return;
		}

		const index = Array.from(monitor.children).indexOf(tab);

		if (index === connection.current?.screen) {
			video.focus();

			return;
		}

		if (index >= 0) {
			choose(index);
		}
	};
	monitor.onpointerout = cancel;
	monitor.onpointercancel = cancel;
	window.addEventListener("blur", cancel);
	document.addEventListener("visibilitychange", cancel);
}
