import { readSession, type State } from "./connection";
import { verifyDevice } from "./identity";
import type { Channel } from "./registration";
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
			room: session.endpoint.target,
			nonce: session.phase.nonce,
			permission: session.auth.permission,
		});

		if (typeof result === "string") {
			return end(ws, result);
		}

		session.auth.generation = result.generation;

		if (
			session.phase.expires <= Date.now() ||
			ws.readyState !== 1 ||
			readSession(ws).phase.stage !== "challenge"
		) {
			throw Error();
		}

		session.phase.session = proof.nonce;

		if (session.endpoint.role === "host") {
			session.phase.expires = 0;
			session.phase.stage = "waiting";
			saveSession(ws, session);
			send(ws, { type: "ready" });

			return;
		}

		return introduce(channel, {
			ws,
			session,
			commitment: proof.commitment,
			name: proof.name,
		});
	};
}

async function introduce(
	{ get, end, valid, ctx }: Channel,
	{
		ws,
		session,
		commitment,
		name,
	}: { ws: WebSocket; session: State; commitment?: string; name?: string },
) {
	const host = get("host");

	if (!host) {
		throw Error();
	}

	const owner = readSession(host);

	if (
		owner.phase.stage !== "waiting" ||
		!owner.auth.device ||
		!owner.auth.generation
	) {
		throw Error();
	}

	if (!(await valid(owner.auth))) {
		end(host, "revoked");

		return end(ws, "denied");
	}

	if (!(await valid(session.auth))) {
		return end(ws, "revoked");
	}

	if (host.readyState !== 1 || ws.readyState !== 1) {
		throw Error();
	}

	const binding = [owner.auth.generation, session.auth.generation]
		.sort()
		.join("");
	introducePair(owner.phase, session.phase);
	saveSession(host, owner);
	saveSession(ws, session);
	await ctx.storage.setAlarm(session.phase.expires);
	send(ws, {
		type: "owner",
		binding,
		device: owner.auth.device,
		nonce: owner.phase.session,
	});
	send(host, {
		type: "request",
		binding,
		commitment,
		device: session.auth.device,
		email: session.endpoint.email,
		nonce: session.phase.session,
		name,
	});
}

function introducePair(owner: State["phase"], viewer: State["phase"]) {
	owner.partner = viewer.nonce;
	viewer.partner = owner.nonce;
	owner.stage = viewer.stage = "introduced";
	owner.expires = viewer.expires = Date.now() + approvalMs;
}
