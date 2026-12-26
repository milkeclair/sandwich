import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

function bindReply(connection, { tray, retry, finish }) {
	window.sandwichReply = (reply) => {
		const session = connection.current;

		if (!session?.token || session.token !== reply.id) {
			return;
		}

		switch (reply.kind) {
			case "blocked":
				session.blockReason = reply.value;
				break;
			case "sharing":
			case "active": {
				tray("sharing");
				session.sharing = true;
				session.active = reply.kind === "active";
				showPartner(session);
				const phase = session.active
					? "遠隔操作中"
					: "共有中・相手の画面表示を待っています";
				const stop = window.sandwichAndroid
					? "「切断」で共有停止"
					: "F12 で切断";
				statusText(`${phase} · ${stop}`);
				query("#identity").textContent = "";
				break;
			}
			case "viewer_revoked":
				session.viewerRevoked();
				break;
			case "revoked":
			case "expired":
				session.halt(reply.kind);
				break;
			case "lost":
				retry(session);
				break;
			case "end":
				finish(reply.value);
				break;
		}
	};
}

function bindConsent(connection, { bridge, finish, request, approve }) {
	query("#share").onclick = (event) => {
		if (
			!event.isTrusted ||
			!bridge ||
			connection.current?.role !== "host" ||
			connection.current.token ||
			!connection.current.device
		) {
			return;
		}

		const session = connection.current;

		if (query("#prompt").hidden) {
			return;
		}

		query("#prompt").hidden = true;
		statusText("相手の確認を待っています…");
		consent(session).catch(() => {
			if (connection.current === session) {
				finish("許可を確認できません。");
			}
		});
	};
	async function consent(session) {
		const { ready } = await request("consent", {
			device: session.device,
			exchange: {
				local: session.nonce,
			},
		});

		if (ready && window.sandwichAndroid) {
			approve(session);
		}
	}
}

export function bindHost(connection, { bridge, tray, request, finish, retry }) {
	bindReply(connection, { tray, retry, finish });
	bindConsent(connection, { bridge, finish, request, approve });
	function approve(session) {
		if (
			session !== connection.current ||
			session.role !== "host" ||
			session.token ||
			!session.device
		) {
			return;
		}

		query("#prompt").hidden = true;
		query("#comparison").hidden = true;
		query("#digits").textContent = "";
		session.token = session.nonce;
		tray("connecting");

		if (window.sandwichAndroid) {
			native(session, "allow");
			statusText("Androidの共有許可を待っています…");

			return;
		}

		statusText("端末間の通信を確立しています…");
	}
	query("#reject").onclick = () => {
		connection.current.pending = false;
		connection.current.ws.send('{"type":"reject"}');
	};
	function native(session, kind) {
		bridge.postMessage(
			`sandwich:${JSON.stringify({ kind, id: session.token })}`,
		);
	}

	return { approve, native };
}
