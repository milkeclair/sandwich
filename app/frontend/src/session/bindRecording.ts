import { journal } from "../journal";
import type { Connection } from "../sessionState";
import type { Bridge } from "../sessionTypes";

export function bindRecording(
	connection: Pick<Connection, "current">,
	bridge: Bridge,
) {
	journal.recordMoves = () => {
		const session = connection.current;

		if (!session?.token || !session.active || session.role !== "host") {
			return;
		}

		const command = {
			kind: "recordMoves",
			id: session.token,
			enabled: journal.isEnabled,
		};
		bridge.postMessage(`sandwich:${JSON.stringify(command)}`);
	};
}
