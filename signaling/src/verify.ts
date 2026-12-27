import { readSession, type State } from "./connection";
import { verifyDevice } from "./identity";
import { introduce } from "./introduce";
import { parentNonce } from "./parentNonce";
import type { Channel } from "./registration";
import { roomRoute } from "./roomRoute";
import { saveSession } from "./saveSession";
import { send } from "./send";

const approvalMs = 60000;
async function identify(
	ws: WebSocket,
	{ session, raw, get }: { session: State; raw: unknown; get: Channel["get"] },
) {
	const { id, proof } = await verifyDevice(raw, {
		...session.endpoint,
		nonce: session.phase.nonce,
	});

	if (
		session.phase.expires <= Date.now() ||
		readSession(ws).phase.stage !== "challenge" ||
		get(session.endpoint.role) !== ws
	) {
		throw Error();
	}

	if (
		session.endpoint.role === "host"
			? id !== session.endpoint.target
			: id === session.endpoint.target || !proof.commitment
	) {
		throw Error();
	}

	if (
		session.auth.permission &&
		(session.auth.receiverKey !== proof.key || session.endpoint.role !== "host")
	) {
		throw Error();
	}

	session.features.lease = proof.lease;
	session.features.viewerRevocation = proof.viewerRevocation;
	session.auth.device = { id, key: proof.key };
	saveSession(ws, session);

	return { device: session.auth.device, proof };
}

export function verify(channel: Channel) {
	const { get, registry, end } = channel;

	return async (ws: WebSocket, raw: unknown) => {
		const session = readSession(ws);
		const { device, proof } = await identify(ws, { session, raw, get });
		const result = await registry().attach(session.endpoint.email, {
			device: { ...device, name: proof.name ?? "", seen: Date.now() },
			room: roomRoute(session.endpoint),
			nonce: session.phase.nonce,
			permission: session.auth.permission,
		});

		if (typeof result === "string") {
			return end(ws, result);
		}

		session.auth.generation = result.generation;

		if (!(await bindParent(registry, session))) {
			return end(ws, "denied");
		}

		if (
			session.phase.expires <= Date.now() ||
			ws.readyState !== 1 ||
			readSession(ws).phase.stage !== "challenge"
		) {
			throw Error();
		}

		session.phase.session = proof.nonce;

		if (session.endpoint.role === "host") {
			return waitHost(channel.ctx, { ws, session });
		}

		return introduce(channel, {
			ws,
			session,
			commitment: proof.commitment,
			name: proof.name,
		});
	};
}

async function bindParent(registry: Channel["registry"], session: State) {
	if (!session.endpoint.handoff) {
		return true;
	}

	const nonce = await parentNonce(registry, {
		target: session.endpoint.target,
		role: session.endpoint.role,
		key: session.auth.device?.key,
		generation: session.auth.generation,
	});

	if (!nonce) {
		return false;
	}

	session.auth.parentNonce = nonce;

	return true;
}

async function waitHost(
	ctx: Channel["ctx"],
	{ ws, session }: { ws: WebSocket; session: State },
) {
	session.phase.expires = session.endpoint.handoff
		? Date.now() + approvalMs
		: 0;
	session.phase.stage = "waiting";
	saveSession(ws, session);

	if (session.phase.expires) {
		await ctx.storage.setAlarm(session.phase.expires);
	}

	send(ws, { type: "ready" });
}
