import { alarm } from "./alarm";
import { connect } from "./connect";
import { readSession, type State } from "./connection";
import { exchange } from "./exchange";
import type { Room } from "./index";
import { roomRoute } from "./roomRoute";

const normalClose = 1000;
export type Registry = Pick<
	DurableObjectStub<Room>,
	"attach" | "active" | "leave" | "handoff"
>;
type Sockets = Pick<
	DurableObjectState,
	"storage" | "acceptWebSocket" | "getWebSockets"
>;
export type Channel = {
	ctx: Sockets;
	registry: (target?: string) => Registry;
	get: (role: string) => WebSocket | undefined;
	end: (ws: WebSocket, reason?: string) => void;
	valid: (auth: State["auth"]) => Promise<boolean> | undefined;
};
export function registration(ctx: Sockets, registry: Channel["registry"]) {
	function disconnect(key: string, nonce: string) {
		for (const ws of ctx.getWebSockets()) {
			const session = readSession(ws);

			if (session.auth.device?.key === key && session.phase.nonce === nonce) {
				end(ws, "revoked");
			}
		}
	}

	function get(role: string) {
		return ctx.getWebSockets(role)[0];
	}

	function valid({ device, generation, permission }: State["auth"]) {
		if (!device || !generation) {
			return;
		}

		return registry().active(device.key, { generation, permission });
	}

	const end = terminate(get);

	async function close(ws: WebSocket) {
		const session = readSession(ws);
		end(ws);

		if (session.auth.device) {
			await registry().leave(session.auth.device.key, {
				room: roomRoute(session.endpoint),
				nonce: session.phase.nonce,
			});
		}
	}

	const channel = { ctx, registry, get, end, valid };

	return {
		connect: connect(channel),
		message: exchange(channel),
		close,
		disconnect,
		alarm: alarm(channel),
	};
}

function terminate(get: Channel["get"]) {
	return function end(ws: WebSocket, reason = "ended") {
		const session = readSession(ws);
		const other = get(session.endpoint.role === "host" ? "viewer" : "host");

		if (
			other &&
			!(
				session.phase.stage === "challenge" &&
				session.endpoint.role === "viewer"
			)
		) {
			const peer = readSession(other);

			if (
				peer.phase.nonce === session.phase.partner &&
				peer.phase.partner === session.phase.nonce
			) {
				const lost =
					reason === "revoked" &&
					peer.endpoint.role === "host" &&
					peer.features.viewerRevocation;
				other.close(normalClose, lost ? "viewer_revoked" : reason);
			}
		}

		ws.close(normalClose, reason);
	};
}
