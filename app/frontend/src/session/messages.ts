import type { Host, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Signal, Wire } from "../sessionTypes";
import { challenge } from "./challenge";
import { comparisons } from "./comparison";
import { handshake } from "./handshake";
import { offer } from "./offer";
import { query } from "./query";
import { ready } from "./ready";

function incoming(
	session: Pick<
		Session,
		| "role"
		| "waiting"
		| "pending"
		| "exchanging"
		| "remote"
		| "device"
		| "email"
		| "name"
	>,
	{
		msg,
		tray,
	}: {
		msg: Pick<Signal, "device" | "binding" | "email" | "name" | "nonce">;
		tray: Services["tray"];
	},
) {
	const { role } = session;

	if (role !== "host") {
		throw Error();
	}

	query("#outcome").textContent = "";
	session.waiting = false;
	query("#home").hidden = true;
	tray("request");
	session.pending = true;
	session.exchanging = true;
	session.remote = msg.nonce;
	session.device = { ...msg.device, binding: msg.binding };
	session.email = msg.email;
	session.name = msg.name;
}

function identify(
	session: Pick<Session, "device" | "pending" | "remote" | "role">,
	{
		msg,
		id,
		exchange,
	}: {
		msg: Signal;
		id: string;
		exchange: (
			session: Pick<
				Session,
				| "role"
				| "waiting"
				| "pending"
				| "exchanging"
				| "remote"
				| "device"
				| "email"
				| "name"
			>,
			msg: Signal,
		) => Promise<void>;
	},
) {
	const { role } = session;

	switch (msg.type) {
		case "viewerKey":
		case "checked":
			if (role !== "host" || !session.pending) {
				throw Error();
			}
			return exchange(session, msg);
		case "hostKey":
			if (role !== "viewer" || msg.device.id !== id) {
				throw Error();
			}
			session.remote = msg.nonce;
			session.device = msg.device;
			return exchange(session, msg);
	}
}

function listenForHost(
	session: Pick<Session, "nonce" | "pending">,
	{ ws, approve }: { ws: Wire; approve: Host["approve"] },
) {
	ws.events.onstarting = (local) => {
		if (session.nonce === local && session.pending) {
			approve(session);
		}
	};
	ws.events.onhost = (payload) => window.sandwichReply?.(JSON.parse(payload));
}

type Listener = Pick<
	Session,
	"nonce" | "role" | "ws" | "wait" | "resume" | "device" | "matched" | "peer"
>;
function listenSocket(
	session: Pick<Session, "ws" | "role" | "nonce" | "pending">,
	approve: Host["approve"],
) {
	const { ws, role } = session;

	if (!ws) {
		throw Error();
	}

	if (role === "host") {
		listenForHost(session, { ws, approve });
	}

	return ws;
}

export function messages(
	connection: Pick<Connection, "current">,
	options: Pick<
		Services,
		| "request"
		| "tray"
		| "approve"
		| "finish"
		| "updates"
		| "prepare"
		| "prepareLinux"
		| "platform"
		| "send"
	>,
) {
	const { request, tray, approve, finish, updates } = options;
	const exchange = comparisons(connection, { request, tray, finish, approve });
	const accept = offer(connection, options);

	return function listen(session: Listener, id: string) {
		const ws = listenSocket(session, approve);
		const { resume } = session;
		ws.events.onmessage = async (payload) => {
			if (connection.current !== session) {
				return;
			}

			// 再試行でも同じ session を使うため、署名待ちの間に通信が変わることがある。

			const nonce = session.nonce;

			try {
				const msg = JSON.parse(payload);

				handshake(msg, updates);

				switch (msg.type) {
					case "challenge":
						await challenge(session, {
							connection,
							options,
							msg,
							payload,
							id,
							ws,
						});
						break;
					case "ready":
						ready(session, { msg, id, connection, tray, finish, resume });
						break;
					case "request":
						clearTimeout(session.wait);
						incoming(session, { msg, tray });
						break;
					case "viewerKey":
					case "checked":
					case "hostKey":
						await identify(session, { msg, id, exchange });
						break;
					case "offer":
						await accept(session, msg);
						break;
				}
			} catch {
				if (connection.current === session && nonce === session.nonce) {
					finish("接続処理に失敗しました。");
				}
			}
		};
	};
}
