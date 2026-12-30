import { locked } from "../pointer/locked";
import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { nativeLock } from "./nativeLock";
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
	const bridge = macCursor ?? window.sandwichAndroid;
	const native = bridge
		? nativeLock(connection, { video, transmit, bridge, changed, failed })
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

	function changed() {
		transmit("reset");
		info.hidden = true;
		tools.querySelector("summary")?.replaceChildren(label(video));
	}
	document.addEventListener("pointerlockchange", changed);
	document.addEventListener("pointerlockerror", failed);
	window.addEventListener("blur", release);
	bindEscape(video, release);
	bindRequest(connection, { video, native, failed, release });
	query("#stage").addEventListener("sessionend", () => {
		release();
		button.hidden = true;
		info.hidden = true;
	});
}

type RequestOptions = {
	video: HTMLCanvasElement;
	native: ReturnType<typeof nativeLock> | undefined;
	failed: () => void;
	release: () => void;
};

function bindRequest(
	connection: Pick<Connection, "current">,
	{ video, native, failed, release }: RequestOptions,
) {
	const button = query("#lockMouse");
	const tools = query("#tools");
	const support = { failed: false };
	const browser =
		typeof video.requestPointerLock === "function" &&
		typeof document.exitPointerLock === "function";
	function available() {
		const session = connection.current;

		return Boolean(
			session?.relativeMouse &&
				session.enabled &&
				!session.consent &&
				!session.desktop &&
				!session.login &&
				(!window.sandwichAndroid || video.hasAttribute("data-mouse")) &&
				!support.failed &&
				(native || browser),
		);
	}

	button.onclick = async (event) => {
		if (!event.isTrusted || !available() || video.hidden) {
			return;
		}

		tools.open = false;
		video.focus({ preventScroll: true });

		if (native) {
			return native.start();
		}

		try {
			await video.requestPointerLock();
		} catch (error) {
			if (error instanceof DOMException && error.name === "NotSupportedError") {
				support.failed = true;
				button.hidden = true;

				return;
			}

			failed();
		}
	};
	function refresh() {
		button.hidden = !available();

		if (button.hidden) {
			query("#lockInfo").hidden = true;
			release();
		}
	}
	tools.addEventListener("toggle", refresh);
	video.addEventListener("inputchange", refresh);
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

function label(video: HTMLCanvasElement) {
	if (!locked(video)) {
		return "操作";
	}

	return window.sandwichAndroid
		? "固定中 · タップで解除"
		: "固定中 · Escで解除";
}
