import { readSession, type State } from "./connection";
import type { Channel } from "./registration";
import { renewalMs } from "./renewal";

import { send } from "./send";

function needsRenewal(session: State, count: number) {
	const waiting = session.phase.stage === "waiting" && session.auth.permission;

	return (
		waiting ||
		(session.phase.stage === "active" && count === 2 && session.auth.device)
	);
}

export function alarm({ ctx, valid, end }: Channel) {
	return async () => {
		const sockets = ctx.getWebSockets();

		for (const ws of sockets) {
			const session = readSession(ws);

			if (session.phase.expires && session.phase.expires <= Date.now()) {
				end(ws, "timeout");
			}

			if (needsRenewal(session, sockets.length)) {
				await ctx.storage.setAlarm(Date.now() + renewalMs);

				if (!(await valid(session.auth))) {
					return end(ws, "revoked");
				}
			}
		}

		if (sockets.length === 2) {
			sockets.forEach(renew);
		}
	};
}

function renew(ws: WebSocket) {
	const session = readSession(ws);

	if (
		session.features.lease &&
		session.phase.stage === "active" &&
		ws.readyState === 1
	) {
		send(ws, { type: "lease" });
	}
}
