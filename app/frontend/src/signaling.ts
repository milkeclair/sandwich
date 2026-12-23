import { identifier } from "./identifier";
import { replies } from "./replies";

type Event = Record<"ID" | "Kind" | "Data", string>;
type Bridge = { postMessage: (raw: string) => void };
type Target = {
	name?: string;
	expected?: { id: string; key: string; binding?: string };
	local?: string;
	isDesktopOnly?: boolean;
};
type Options = {
	path: string;
	login: () => void;
	shouldVerify?: boolean;
	target?: Target;
};
type Events = {
	onstarting?: (local: string) => void;
	onhost?: (payload: string) => void;
	onretry?: (seconds: number) => void;
	onopen?: () => void;
	onmessage?: (payload: string) => void;
	onclose?: (event: { reason: string }) => void;
};
function sender(
	bridge: Bridge,
	{ id, path, target }: { id: string; path: string; target: Target },
) {
	return (action: string, payload = "") => {
		const connecting = action === "connect";
		bridge.postMessage(
			"sandwich:signal:" +
				JSON.stringify({
					ID: id,
					Action: action,
					Path: path,
					Data: payload,
					Local: connecting ? target.local : undefined,
					DesktopOnly: connecting && target.isDesktopOnly ? true : undefined,
					Expected: connecting ? target.expected : undefined,
					Name: connecting ? (target.name ?? "") : undefined,
				}),
		);
	};
}

export function connect(
	bridge: Bridge,
	{ path, login, shouldVerify = false, target = {} }: Options,
) {
	const id = identifier();
	const post = sender(bridge, { id, path, target });
	const events: Events = {};
	function online() {
		if (replies.signalReply === receive) {
			post("online");
		}
	}

	function receive(event: Event) {
		if (event.ID !== id) {
			return;
		}

		window.removeEventListener("online", online);

		switch (event.Kind) {
			case "login":
				login();
				break;
			case "retry":
				window.addEventListener("online", online, { once: true });
				events.onretry?.(Number(event.Data));
				break;
			case "open":
				events.onopen?.();
				break;
			case "starting":
				events.onstarting?.(event.Data);
				break;
			case "host":
				events.onhost?.(event.Data);
				break;
			case "message":
				events.onmessage?.(event.Data);
				break;
			case "close":
				events.onclose?.({ reason: event.Data });
				break;
		}
	}
	replies.signalReply = receive;
	post("connect", shouldVerify ? "verify" : "");

	return {
		events,
		send: (payload: string) => post("send", payload),
		close() {
			window.removeEventListener("online", online);

			if (replies.signalReply === receive) {
				delete replies.signalReply;
			}

			post("close");
		},
	};
}
