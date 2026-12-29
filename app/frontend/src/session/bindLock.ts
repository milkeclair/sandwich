import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { query } from "./query";

export function bindLock(
	connection: Pick<Connection, "current">,
	{ video, transmit }: Pick<Services, "video" | "transmit">,
) {
	const button = query("#lockMouse");
	const info = query("#lockInfo");
	const tools = query("#tools");
	button.hidden = !!window.sandwichAndroid;

	function release() {
		if (document.pointerLockElement === video) {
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

		try {
			await video.requestPointerLock();
		} catch {
			failed();
		}
	};
	document.addEventListener("pointerlockchange", () => {
		transmit("reset");
		info.hidden = true;
		tools
			.querySelector("summary")
			?.replaceChildren(
				document.pointerLockElement === video ? "固定中 · Escで解除" : "操作",
			);
	});
	document.addEventListener("pointerlockerror", failed);
	window.addEventListener("blur", release);
	document.addEventListener(
		"keydown",
		(event) => {
			if (event.key === "Escape" && document.pointerLockElement === video) {
				event.stopImmediatePropagation();
				release();
			}
		},
		{ capture: true },
	);
	query("#stage").addEventListener("sessionend", () => {
		release();
		info.hidden = true;
	});
}
