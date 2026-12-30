import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { query } from "./query";
import { viewerFocused } from "./viewerFocused";

export function bindIme(
	connection: Pick<Connection, "current">,
	{
		video,
		transmit,
		macCursor,
	}: Pick<Services, "video" | "transmit" | "macCursor">,
) {
	function send(code: string) {
		transmit("key", { code, down: true });
		transmit("key", { code, down: false });
	}

	if (macCursor) {
		const recent = { code: "", at: 0 };
		window.sandwichIme = (code) => {
			if (connection.current?.touchOnly || !viewerFocused(connection, video)) {
				return;
			}

			const now = performance.now();
			const duplicateMs = 250;

			if (recent.code === code && now - recent.at < duplicateMs) {
				return;
			}

			recent.code = code;
			recent.at = now;
			send(code);
		};
	}

	function press(code: string) {
		return (event: MouseEvent) => {
			const session = connection.current;

			if (
				!event.isTrusted ||
				!session?.enabled ||
				session.touchOnly ||
				session.role !== "viewer" ||
				session.consent ||
				video.hidden
			) {
				return;
			}

			query("#tools").open = false;
			video.focus({ preventScroll: true });
			send(code);
		};
	}
	query("#imeOn").onclick = press("IMEOn");
	query("#imeOff").onclick = press("IMEOff");
}
