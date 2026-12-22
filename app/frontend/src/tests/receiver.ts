import { replies } from "../replies";
import { self } from "./self";
export type Current = { id: string; session: string; local: string };
function activity() {
	const modes: string[] = [];
	const sent: string[] = [];
	const permissions: string[] = [];

	const pending: number[] = [];
	const connections: string[] = [];
	const paths: string[] = [];
	const expected: unknown[] = [];

	return {
		modes,
		sent,
		permissions,
		pending,
		routes: { connections, paths, expected },
	};
}

function signals(
	current: Current,
	{ sent, routes }: Pick<ReturnType<typeof activity>, "sent" | "routes">,
) {
	const { connections, paths, expected } = routes;

	return function signal(raw: string) {
		const command = JSON.parse(raw.slice("sandwich:signal:".length));

		if (command.Action === "connect") {
			current.id = command.ID;
			connections.push(current.id);
			paths.push(command.Path);
			expected.push(command.Expected);
		}

		if (command.Action === "send") {
			const message = JSON.parse(command.Data);
			sent.push(message.signature);
		}

		if (command.Action === "online") {
			sent.push("online");
		}

		if (command.Action === "close") {
			sent.push("close");
		}
	};
}

export function bridge(
	current: Current,
	{ token, automatic }: { token: string; automatic: boolean },
) {
	const log = activity();
	const { modes, sent, permissions, pending, routes } = log;
	const signal = signals(current, { sent, routes });
	function reply(seq: number, shouldRetry: boolean) {
		replies.deviceReply?.({
			retry: shouldRetry ? { attempt: 1, seconds: 1, limit: 3 } : undefined,
			seq,
			failed: false,
			self,
			devices: [],
			known: automatic,
			automatic,
			signature: "",
		});
	}

	function deviceMessage(raw: string) {
		const { action, seq } = JSON.parse(raw.slice("sandwich:devices:".length));

		if (action === "sign") {
			pending.push(seq);
		} else {
			reply(seq, action === "retry");
		}
	}

	function postMessage(input: string) {
		const raw = token
			? input.replace(`sandwich:${token}:`, "sandwich:")
			: input;

		if (raw.startsWith("sandwich:{")) {
			const { kind, id } = JSON.parse(raw.slice("sandwich:".length));

			if (kind === "allow") {
				permissions.push(id);
				current.session = id;
			}
		}

		if (raw.startsWith("sandwich:tray:")) {
			modes.push(raw.slice("sandwich:tray:".length));
		}

		if (raw.startsWith("sandwich:devices:")) {
			deviceMessage(raw);
		}

		if (raw.startsWith("sandwich:signal:")) {
			signal(raw);
		}
	}

	return { log, postMessage };
}
