import { requests } from "../copyRequests";
import { replies } from "../replies";
import type { Session } from "../sessionState";
import { showSync } from "./showSync";

const pollMs = 200;
const backlogLimit = 16384;
const limit = 12288;

type Screen = Pick<
	Session,
	| "active"
	| "enabled"
	| "generation"
	| "channel"
	| "nonce"
	| "stopText"
	| "sendOnly"
>;
type Packet = { clipboard: unknown; value?: unknown; sendOnly?: boolean };

export function syncText(session: Screen, packet: Packet) {
	const bridge = requests.desktop ?? window.sandwichAndroid;
	const id = session.nonce;
	const wire = session.channel;

	if (!id || !bridge || !session.active || wire?.readyState !== "open") {
		return;
	}

	function notify(action: string, value?: string) {
		bridge?.postMessage(
			`sandwich:clipboard:${JSON.stringify({ action, id, value })}`,
		);
	}

	if (
		packet.clipboard === "text" &&
		!session.sendOnly &&
		session.stopText &&
		session.enabled &&
		typeof packet.value === "string" &&
		packet.value.length <= limit
	) {
		notify("write", packet.value);

		return;
	}

	if (packet.clipboard !== "start" || session.stopText) {
		return;
	}

	session.sendOnly = packet.sendOnly === true;
	start(session, { notify, wire, id });
}

type Transfer = {
	id: string;
	wire: NonNullable<Screen["channel"]>;
	notify: (action: string) => void;
};

function start(session: Screen, { notify, wire, id }: Transfer) {
	notify("start");
	const label = showSync(session.sendOnly ? "sender" : "both");

	const read = window.sandwichAndroid
		? undefined
		: setInterval(() => {
				if (
					session.enabled &&
					wire.readyState === "open" &&
					wire.bufferedAmount <= backlogLimit
				) {
					notify("read");
				}
			}, pollMs);
	replies.textReply = (nonce, value) => {
		if (
			nonce === id &&
			(!window.sandwichAndroid || (document.hasFocus() && !document.hidden)) &&
			wire.bufferedAmount <= backlogLimit &&
			session.enabled &&
			session.stopText &&
			wire.readyState === "open" &&
			value.length <= limit
		) {
			wire.send(
				JSON.stringify({
					kind: "clipboard",
					generation: session.generation,
					value,
				}),
			);
		}
	};
	session.stopText = () => {
		clearInterval(read);
		delete replies.textReply;
		delete session.stopText;
		delete session.sendOnly;

		if (label) {
			label.hidden = true;
		}

		notify("stop");
	};
}
