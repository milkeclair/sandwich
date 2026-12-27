import type { Session } from "../sessionState";
import type { Bridge } from "../sessionTypes";

export function transport(session: Pick<Session, "nonce">, bridge: Bridge) {
	const id = session.nonce;
	const sequence = { value: 0 };
	function post(event: object) {
		bridge.postMessage(
			`sandwich:desktop:${JSON.stringify({ ...event, id, seq: ++sequence.value })}`,
		);
	}

	const channel = {
		readyState: "open",
		bufferedAmount: 0,
		send(raw: string) {
			const event = JSON.parse(raw);

			if (channel.readyState !== "open" || event.kind === "stop") {
				return;
			}

			post(event);
		},
	};

	return { channel, post };
}
