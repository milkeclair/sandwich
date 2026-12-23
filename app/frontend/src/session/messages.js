import { version } from "../../../../signaling/src/release";
import { challenge } from "./challenge";
import { comparisons } from "./comparison";
import { query } from "./query";
import { statusText } from "./status";

const resumeTimeoutMs = 15000;

function ready(session, { msg, id, connection, tray, finish, resume }) {
	const { role } = session;

	if (role !== "host" || typeof msg.nonce !== "string" || !msg.nonce) {
		throw Error();
	}

	session.nonce = msg.nonce;
	session.login = false;
	tray(resume ? "resuming" : "listening");
	query("#waiting").hidden = false;
	query("#number").textContent = id;

	if (resume) {
		statusText("直前の端末からの再接続を待っています。");
		session.wait = setTimeout(() => {
			if (connection.current === session) {
				finish("再接続の待機時間を過ぎました。");
			}
		}, resumeTimeoutMs);
	} else {
		session.waiting = true;
		query("#home").hidden = false;
		query("#receive").hidden = true;
		query("#saveEndpoint").disabled = true;
		statusText("受付中 · まだ画面は送信していません");
		connection.deferredCheck?.();
	}
}

function incoming(session, { msg, tray }) {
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

function offer(connection, { request, prepare, prepareLinux, platform, send }) {
	async function verify(session, msg) {
		await request("verify", {
			device: session.device,
			description: {
				type: msg.type,
				sdp: msg.sdp,
				signature: msg.signature,
				local: session.nonce,
				remote: session.remote,
			},
		});
	}

	return async (session, msg) => {
		if (!session.device || !session.matched) {
			throw Error();
		}

		query("#comparison").hidden = true;
		query("#digits").textContent = "";
		await verify(session, msg);

		if (connection.current !== session) {
			return;
		}

		if (platform === "linux") {
			prepareLinux(session, msg.sdp);

			return;
		}

		prepare(session);
		await session.peer.setRemoteDescription(msg);
		await send(session);
	};
}

function identify(session, { msg, id, exchange }) {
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

function listenForHost(session, { ws, approve }) {
	ws.events.onstarting = (local) => {
		if (session.nonce === local && session.pending) {
			approve(session);
		}
	};
	ws.events.onhost = (payload) => window.sandwichReply?.(JSON.parse(payload));
}

function handshake(msg, updates) {
	if (msg.type === "challenge" || msg.type === "ready") {
		updates.textContent =
			typeof msg.version === "string" && msg.version !== version
				? "仲介先とバージョンが異なります · 更新を確認"
				: `${version} · 更新を確認`;
	}
}

export function messages(connection, options) {
	const { request, tray, approve, finish, updates } = options;
	const exchange = comparisons(connection, { request, tray, finish, approve });
	const accept = offer(connection, options);

	return function listen(session, id) {
		const { ws, role, resume } = session;

		if (role === "host") {
			listenForHost(session, { ws, approve });
		}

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
