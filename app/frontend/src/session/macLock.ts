import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { movement } from "./movement";
import { viewerFocused } from "./viewerFocused";

type MacOptions = Pick<Services, "video" | "transmit" | "macCursor"> & {
	changed: () => void;
	failed: () => void;
};

export function macLock(
	connection: Pick<Connection, "current">,
	{ video, transmit, macCursor, changed, failed }: MacOptions,
) {
	bindMotion(connection, { video, transmit });
	const lock = { pending: false };

	function release() {
		if (!lock.pending && !video.hasAttribute("data-locked")) {
			return;
		}

		lock.pending = false;
		macCursor?.postMessage("sandwich:unlock");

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
			macCursor?.postMessage("sandwich:unlock");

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
			macCursor?.postMessage("sandwich:lock");
		},
	};
}

function bindMotion(
	connection: Pick<Connection, "current">,
	{ video, transmit }: Pick<MacOptions, "video" | "transmit">,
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
