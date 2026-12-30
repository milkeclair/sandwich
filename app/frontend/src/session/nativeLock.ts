import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { movement } from "./movement";
import { viewerFocused } from "./viewerFocused";

type LockOptions = Pick<Services, "video" | "transmit" | "bridge"> & {
	changed: () => void;
	failed: () => void;
};

export function nativeLock(
	connection: Pick<Connection, "current">,
	{ video, transmit, bridge, changed, failed }: LockOptions,
) {
	bindMotion(connection, { video, transmit });

	if (window.sandwichAndroid) {
		bindMouse(connection, { video, transmit });
		bridge.postMessage("sandwich:mouse");
	}

	const lock = { pending: false };

	function release() {
		if (!lock.pending && !video.hasAttribute("data-locked")) {
			return;
		}

		lock.pending = false;
		bridge.postMessage("sandwich:unlock");

		if (video.hasAttribute("data-locked")) {
			video.removeAttribute("data-locked");
			changed();
		}
	}

	window.sandwichLock = (status) => {
		if (
			status === "locked" &&
			(!lock.pending || !viewerFocused(connection, video))
		) {
			bridge.postMessage("sandwich:unlock");

			return;
		}

		lock.pending = false;

		if (status === "failed") {
			failed();

			return;
		}

		if (video.hasAttribute("data-locked") !== (status === "locked")) {
			video.toggleAttribute("data-locked", status === "locked");
			changed();
		}
	};
	video.addEventListener("blur", release);
	window.addEventListener("pagehide", release);

	return {
		release,
		start() {
			lock.pending = true;
			bridge.postMessage("sandwich:lock");
		},
	};
}

function bindMotion(
	connection: Pick<Connection, "current">,
	{ video, transmit }: Pick<LockOptions, "video" | "transmit">,
) {
	const move = movement(connection, { video, transmit });
	window.sandwichMotion = (movementX, movementY) => {
		if (
			viewerFocused(connection, video) &&
			video.hasAttribute("data-locked") &&
			Number.isFinite(movementX) &&
			Number.isFinite(movementY)
		) {
			move({
				type: "pointermove",
				movementX,
				movementY,
				clientX: 0,
				clientY: 0,
			});
		}
	};
}

function bindMouse(
	connection: Pick<Connection, "current">,
	{ video, transmit }: Pick<LockOptions, "video" | "transmit">,
) {
	function active() {
		return (
			video.hasAttribute("data-locked") &&
			video.hasAttribute("data-mouse") &&
			viewerFocused(connection, video)
		);
	}
	window.sandwichMouse = (connected) => {
		video.toggleAttribute("data-mouse", connected);
		video.dispatchEvent(new Event("inputchange"));
	};
	window.sandwichButton = (code, down) => {
		if (active()) {
			transmit("button", { relative: true, code, down });
		}
	};
	window.sandwichWheel = (delta) => {
		if (!active() || !Number.isFinite(delta) || !delta) {
			return;
		}

		const step = 120;
		video.dispatchEvent(new WheelEvent("wheel", { deltaY: -delta * step }));
	};
}
