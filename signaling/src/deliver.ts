import type { State } from "./connection";
import type { Channel } from "./registration";
import { renewalMs } from "./renewal";
import { saveSession } from "./saveSession";
import { send } from "./send";

const permissionMs = 120000;
const negotiationMs = 60000;

export async function deliver(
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
