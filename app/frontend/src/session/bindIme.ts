import type { Services } from "../sessionActions";
import type { Connection } from "../sessionState";
import { query } from "./query";

export function bindIme(
	connection: Pick<Connection, "current">,
	{ video, transmit }: Pick<Services, "video" | "transmit">,
) {
	function press(code: string) {
		return (event: MouseEvent) => {
			const session = connection.current;

			if (
				!event.isTrusted ||
				!session?.enabled ||
				session.role !== "viewer" ||
				session.consent ||
				video.hidden
			) {
				return;
			}

			query("#tools").open = false;
			video.focus({ preventScroll: true });
			transmit("key", { code, down: true });
			transmit("key", { code, down: false });
		};
	}
	query("#imeOn").onclick = press("IMEOn");
	query("#imeOff").onclick = press("IMEOff");
}
