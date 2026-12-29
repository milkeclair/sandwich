import { locked } from "../pointer/locked";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { macLock } from "./macLock";
import { query } from "./query";

export function bindLock(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
		macCursor,
	}: Pick<Services, "video" | "transmit" | "macCursor">,
) {
	const button = query("#lockMouse");
	const info = query("#lockInfo");
	const tools = query("#tools");
	button.hidden = !!window.sandwichAndroid;

	const native = macCursor
		? macLock(connection, { video, transmit, macCursor, changed, failed })
		: undefined;

	function release() {
		if (native) {
			return native.release();
		}

		if (locked(video)) {
			document.exitPointerLock();
		}
	}

	function failed() {
		info.hidden = false;
		info.textContent = "この環境ではマウスを固定できません。";
		tools.open = true;
	}

	button.onclick = async (event) => {
		if (!event.isTrusted || !connection.current?.enabled || video.hidden) {
			return;
		}

		tools.open = false;
		video.focus({ preventScroll: true });

		if (native) {
			return native.start();
		}

		try {
			await video.requestPointerLock();
		} catch {
			failed();
		}
	};
	function changed() {
		transmit("reset");
		info.hidden = true;
		tools
			.querySelector("summary")
			?.replaceChildren(locked(video) ? "固定中 · Escで解除" : "操作");
	}
	document.addEventListener("pointerlockchange", changed);
	document.addEventListener("pointerlockerror", failed);
	window.addEventListener("blur", release);
	bindEscape(video, release);
	query("#stage").addEventListener("sessionend", () => {
		release();
		info.hidden = true;
	});
}

function bindEscape(video: HTMLCanvasElement, release: () => void) {
	document.addEventListener(
		"keydown",
		(event) => {
			if (event.key === "Escape" && video.isConnected && locked(video)) {
				event.stopImmediatePropagation();
				release();
			}
		},
		{ capture: true },
	);
}
