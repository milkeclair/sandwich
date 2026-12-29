import type { Bridge } from "../sessionTypes";
import { query } from "./query";

export function bindFullscreen(video: HTMLCanvasElement, bridge: Bridge) {
	query("#full").hidden = !bridge;
	const tools = query("#tools");
	const fullscreen = { hasRequested: false };
	query("#full").onclick = (event) => {
		if (!event.isTrusted || video.hidden) {
			return;
		}

		tools.open = false;
		fullscreen.hasRequested = true;
		bridge.postMessage("sandwich:fullscreen");
		video.focus({ preventScroll: true });
	};
	query("#stage").addEventListener("sessionend", () => {
		if (fullscreen.hasRequested) {
			fullscreen.hasRequested = false;
			bridge.postMessage("sandwich:windowed");
		}
	});
}
