import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { bindTouch } from "../touch/bindTouch";
import { background } from "./background";
import { bindIme } from "./bindIme";
import { bindLock } from "./bindLock";
import { cursorVisibility } from "./cursorVisibility";

import { query } from "./query";

type BindViewportOptions = Pick<Services, "macCursor"> & {
	video: HTMLCanvasElement;
	zoom: Services["zoom"];
	transmit: Services["transmit"];
	finish: Services["finish"];
};

export function bindViewport(
	connection: Pick<Connection, "current">,
	{ video, zoom, transmit, finish, macCursor }: BindViewportOptions,
) {
	const touch =
		window.sandwichAndroid || navigator.maxTouchPoints > 0
			? bindTouch(connection, { video, zoom, transmit })
			: undefined;
	const tools = query("#tools");
	video.addEventListener("blur", () =>
		cursorVisibility(video, { isActive: false }),
	);
	video.addEventListener("focus", () =>
		cursorVisibility(video, { isActive: document.hasFocus() }),
	);
	window.addEventListener("blur", () =>
		cursorVisibility(video, { isActive: false }),
	);
	window.addEventListener("focus", () =>
		cursorVisibility(video, { isActive: true }),
	);
	bindLock(connection, { video, transmit, macCursor });
	bindIme(connection, { video, transmit, macCursor });
	bindMenu(connection, { video, hasTouch: !!touch });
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
		video.parentElement?.toggleAttribute("data-scroll", !fit);
		video.parentElement?.scrollTo(0, 0);
	}
	zoom.onchange = () => {
		transmit("reset");
		scale();
		video.focus({ preventScroll: true });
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
	const change = background(connection, { transmit, finish });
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

		change?.(connection.current);
	});
	window.addEventListener("pagehide", () =>
		finish("接続を終了しました。", { pause: true }),
	);
}

function bindMenu(
	connection: Pick<Connection, "current">,
	{ video, hasTouch }: { video: HTMLCanvasElement; hasTouch: boolean },
) {
	const tools = query("#tools");
	function refresh() {
		const session = connection.current;
		const restricted = !!session?.consent || !!session?.desktop;
		query("#imeOn").hidden = query("#imeOff").hidden =
			restricted || !session?.enabled || !!session.touchOnly;

		if (hasTouch) {
			query("#touchControl").hidden =
				!!session?.consent || session?.protocol === "physical-signin";
		}

		if (restricted) {
			query("#quality").hidden = query("#rate").hidden = true;
		}
	}
	tools.addEventListener("toggle", refresh);
	video.addEventListener("inputchange", refresh);
}
