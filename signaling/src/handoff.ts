import { readSession, type State } from "./connection";
import type { Channel } from "./registration";

export type HandoffPeer = {
	role: State["endpoint"]["role"];
	key: string;
	generation: string;
};

function current(ws: WebSocket | undefined) {
	if (ws?.readyState !== 1) {
		return;
	}

	const connection = readSession(ws);

	return connection.phase.stage === "active" && connection.features.rdp
		? connection
		: undefined;
}

export function handoffPeer({ get, valid }: Pick<Channel, "get" | "valid">) {
	return async ({ role, key, generation }: HandoffPeer) => {
		const host = get("host");
		const viewer = get("viewer");
		const owner = current(host);
		const client = current(viewer);
		const side = role === "host" ? owner : client;

		if (
			!owner ||
			!client ||
			owner.phase.partner !== client.phase.nonce ||
			client.phase.partner !== owner.phase.nonce ||
			side?.auth.device?.key !== key ||
			side.auth.generation !== generation
		) {
			return null;
		}

		if (!(await valid(owner.auth)) || !(await valid(client.auth))) {
			return null;
		}

		return get("host") === host &&
			get("viewer") === viewer &&
			current(host) &&
			current(viewer)
			? owner.phase.nonce
			: null;
	};
}
