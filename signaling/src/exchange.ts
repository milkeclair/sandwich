import { readSession, type State } from "./connection";
import { advance } from "./negotiation";
import type { Channel } from "./registration";
import { renewalMs } from "./renewal";
import { saveSession } from "./saveSession";
import { send } from "./send";
import { verify } from "./verify";

const messageLimit = 60000;
const permissionMs = 120000;
const negotiationMs = 60000;
export function exchange(channel: Channel) {
	const check = verify(channel);
	const forward = relay(channel);

	return async function message(ws: WebSocket, raw: string | ArrayBuffer) {
		try {
			const session = readSession(ws);

			if (
				typeof raw !== "string" ||
				raw.length > messageLimit ||
				(session.phase.expires && session.phase.expires <= Date.now())
			) {
				throw Error();
			}

			const msg = JSON.parse(raw);

			if (session.phase.stage === "challenge") {
				return await check(ws, msg);
			}

			await forward(ws, { session, msg });
		} catch {
			channel.end(ws, "invalid");
		}
	};
}

function relay({ get, end, valid, ctx }: Channel) {
	return async (
		ws: WebSocket,
		{
			session,
			msg,
		}: { session: State; msg: { type?: string; reason?: string } },
	) => {
		const { other, peer } = partner(get, session);
		const reason = rejection(session, msg);

		if (reason) {
			return end(ws, reason);
		}

		const [next, signal] = advance(
			{ role: session.endpoint.role, stage: session.phase.stage },
			msg,
		);

		if (next === "permissions" || next === "offered" || next === "active") {
			const revoked = await revokedSocket(valid, {
				ws,
				sender: session.auth,
				other,
				recipient: peer.auth,
			});

			if (revoked) {
				return end(revoked, "revoked");
			}

			assertOpen({ ws, other }, session.phase.stage);
		}

		await deliver({ session, peer, ws, other }, { ctx, next, signal });
	};
}

function partner(get: Channel["get"], session: State) {
	const other = get(session.endpoint.role === "host" ? "viewer" : "host");

	if (!other) {
		throw Error();
	}

	const peer = readSession(other);

	if (
		session.phase.partner !== peer.phase.nonce ||
		peer.phase.partner !== session.phase.nonce ||
		session.phase.stage !== peer.phase.stage ||
		!session.auth.device ||
		!peer.auth.device
	) {
		throw Error();
	}

	return { other, peer };
}

function rejection(session: State, msg: { type?: string; reason?: string }) {
	if (
		session.endpoint.role === "host" &&
		(session.phase.stage === "permissions" ||
			session.phase.stage === "pending" ||
			session.phase.stage === "comparing") &&
		msg.type === "reject"
	) {
		if (
			session.phase.stage === "pending" &&
			msg.reason === "screen_unavailable"
		) {
			return "screen_unavailable";
		}

		return msg.reason === "approval_required"
			? "approval_required"
			: "rejected";
	}
}

async function revokedSocket(
	valid: Channel["valid"],
	{
		ws,
		sender,
		other,
		recipient,
	}: {
		ws: WebSocket;
		sender: State["auth"];
		other: WebSocket;
		recipient: State["auth"];
	},
) {
	if (!(await valid(sender))) {
		return ws;
	}

	if (!(await valid(recipient))) {
		return other;
	}
}

function assertOpen(
	{ ws, other }: { ws: WebSocket; other: WebSocket },
	stage: State["phase"]["stage"],
) {
	if (
		ws.readyState !== 1 ||
		other.readyState !== 1 ||
		readSession(ws).phase.stage !== stage ||
		readSession(ws).phase.expires <= Date.now()
	) {
		throw Error();
	}
}

async function deliver(
	{
		session,
		peer,
		ws,
		other,
	}: { session: State; peer: State; ws: WebSocket; other: WebSocket },
	{
		ctx,
		next,
		signal,
	}: { ctx: Channel["ctx"]; next: State["phase"]["stage"]; signal: object },
) {
	const waiting = session.phase.stage === "permissions";
	session.phase.stage = peer.phase.stage = next;

	if (next === "active") {
		session.phase.expires = peer.phase.expires = 0;
	} else if (next === "permissions" || waiting) {
		session.phase.expires = peer.phase.expires =
			Date.now() + (waiting ? negotiationMs : permissionMs);
	}

	saveSession(ws, session);
	saveSession(other, peer);

	if (next === "permissions" || waiting) {
		await ctx.storage.setAlarm(session.phase.expires);
	}

	// 操作側の既存クライアントはofferを待っている。権限待ちの通知は仲介内に留める。
	if (next !== "permissions") {
		send(other, signal);
	}

	if (next === "active") {
		await ctx.storage.setAlarm(Date.now() + renewalMs);
	}
}
