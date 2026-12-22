import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

export function bindHost(state, { bridge, tray, request, finish, retry }) {
	query("#share").onclick = (e) => {
		if (
			!e.isTrusted ||
			!bridge ||
			state.current?.role !== "host" ||
			state.current.token ||
			!state.current.device
		) {
			return;
		}

		const session = state.current;

		if (query("#prompt").hidden) {
			return;
		}

		query("#prompt").hidden = true;
		statusText("相手の確認を待っています…");
		consent(session).catch(() => {
			if (state.current === session) {
				finish("許可を確認できません。");
			}
		});
	};
	async function consent(session) {
		const { ready } = await request(
			"consent",
			session.device,
			undefined,
			undefined,
			{
				local: session.nonce,
			},
		);

		if (ready && window.sandwichAndroid) {
			approve(session);
		}
	}

	function approve(session) {
		if (
			session !== state.current ||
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
		}

		statusText("端末間の通信を確立しています…");
	}
	query("#reject").onclick = () => {
		state.current.pending = false;
		state.current.ws.send('{"type":"reject"}');
	};
	function native(session, kind) {
		bridge.postMessage(
			"sandwich:" + JSON.stringify({ kind, id: session.token }),
		);
	}
	window.sandwichReply = (reply) => {
		const session = state.current;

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
				statusText(phase + " · " + stop);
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

	return { approve, native };
}
