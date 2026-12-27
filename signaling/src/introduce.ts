import { readSession, type State } from "./connection";
import type { Channel } from "./registration";
import { saveSession } from "./saveSession";
import { send } from "./send";

const approvalMs = 60000;

export async function introduce(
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

	if (
		host.readyState !== 1 ||
		ws.readyState !== 1 ||
		owner.auth.parentNonce !== session.auth.parentNonce
	) {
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
