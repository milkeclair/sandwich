import { readSession, type State } from "./connection";
import type { Channel } from "./registration";
import { renewalMs } from "./renewal";
import { send } from "./send";

type Participant = { ws: WebSocket; session: State };

function paired(left: State, right: State) {
	return (
		left.endpoint.role !== right.endpoint.role &&
		left.endpoint.target === right.endpoint.target &&
		left.phase.nonce &&
		right.phase.nonce &&
		left.phase.partner === right.phase.nonce &&
		right.phase.partner === left.phase.nonce
	);
}

async function renew(
	pair: Participant[],
	{ valid, end }: Pick<Channel, "valid" | "end">,
) {
	for (const { ws, session } of pair) {
		if (!session.auth.device || !(await valid(session.auth))) {
			return end(ws, "revoked");
		}
	}

	// 台帳を照合している間に接続が入れ替わったら、古い結果で延長しない。
	for (const { ws, session } of pair) {
		const current = readSession(ws);

		if (
			ws.readyState !== 1 ||
			current.phase.stage !== "active" ||
			current.phase.nonce !== session.phase.nonce ||
			current.phase.partner !== session.phase.partner
		) {
			return;
		}
	}

	for (const { ws, session } of pair) {
		if (session.features.lease) {
			send(ws, { type: "lease" });
		}
	}
}

function pending({ ctx, end }: Pick<Channel, "ctx" | "end">) {
	const active: Participant[] = [];
	const waiting: Participant[] = [];
	const now = Date.now();
	const deadlines: number[] = [];

	for (const ws of ctx.getWebSockets()) {
		if (ws.readyState !== 1) {
			continue;
		}

		const session = readSession(ws);
		const { stage, expires } = session.phase;

		if (expires && expires <= now) {
			end(ws, "timeout");
			continue;
		}

		if (expires) {
			deadlines.push(expires);
		}

		if (stage === "active") {
			active.push({ ws, session });
		} else if (stage === "waiting" && session.auth.permission) {
			waiting.push({ ws, session });
		}
	}

	if (active.length || waiting.length) {
		deadlines.push(now + renewalMs);
	}

	return { active, waiting, next: Math.min(...deadlines) };
}

export function alarm(channel: Channel) {
	const { ctx, valid, end } = channel;

	return async () => {
		const { active, waiting, next } = pending(channel);

		if (Number.isFinite(next)) {
			await ctx.storage.setAlarm(next);
		}

		for (const { ws, session } of waiting) {
			if (!(await valid(session.auth))) {
				end(ws, "revoked");
			}
		}

		const [first, second] = active;

		if (active.length === 2 && paired(first.session, second.session)) {
			await renew(active, channel);
		}
	};
}
