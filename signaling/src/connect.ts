import { readSession, type State } from "./connection";
import type { Channel } from "./registration";
import { version } from "./release";
import { saveSession } from "./saveSession";
import { send } from "./send";

const challengeMs = 30000;
function receiver(headers: Headers) {
	const permission = headers.get("X-Receiver-Permission");

	return permission
		? { permission, receiverKey: headers.get("X-Receiver-Key") ?? "" }
		: {};
}

export function connect({ ctx, get }: Pick<Channel, "ctx" | "get">) {
	return async (request: Request) => {
		const url = new URL(request.url);
		const role = url.pathname.startsWith("/v2/host/") ? "host" : "viewer";
		const target = url.pathname.split("/").pop();
		const email = request.headers.get("X-Verified-Email");

		if (!target || !email) {
			return new Response(null, { status: 403 });
		}

		const host = get("host");

		if (role === "viewer" && !host) {
			return new Response(null, { status: 404 });
		}

		if (
			get(role) ||
			(role === "viewer" && host && readSession(host).phase.stage !== "waiting")
		) {
			return new Response(null, { status: 409 });
		}

		const pair = new WebSocketPair();
		const ws = pair[1];

		const session: State = {
			endpoint: {
				role,
				target,
				email,
				origin: `${url.origin}/`,
				...(url.search === "?handoff=1" ? { handoff: true } : {}),
			},
			phase: {
				stage: "challenge",
				nonce: crypto.randomUUID(),
				expires: Date.now() + challengeMs,
			},
			auth: receiver(request.headers),
			features: {},
		};
		ctx.acceptWebSocket(ws, [role]);
		saveSession(ws, session);
		await ctx.storage.setAlarm(session.phase.expires);
		send(ws, {
			type: "challenge",
			nonce: session.phase.nonce,
			version,
			lease: true,
			permissions: true,
		});

		return upgrade(pair[0], session.endpoint);
	};
}

function upgrade(
	webSocket: WebSocket,
	{ handoff }: Pick<State["endpoint"], "handoff">,
) {
	return new Response(null, {
		status: 101,
		webSocket,
		headers: handoff ? { "Sandwich-Handoff": "v1" } : {},
	});
}
