import { query } from "./query";
import { statusText } from "./status";

export function comparisons(state, { request, finish, tray, approve }) {
	function show(code, viewer) {
		if (!/^[0-9]{3} [0-9]{3} [0-9]{3}$/.test(code)) {
			throw Error();
		}

		query("#digits").textContent = code;
		query("#comparison").hidden = false;
		query("#match").hidden = !viewer;
	}

	async function matched(session) {
		if (session.sent) {
			return;
		}

		session.sent = true;
		const { signature } = await request(
			"matched",
			session.device,
			undefined,
			undefined,
			{
				local: session.nonce,
			},
		);

		if (state.current !== session) {
			return;
		}

		session.ws.send(JSON.stringify({ type: "checked", signature }));
		session.matched = true;
		query("#match").hidden = true;
		statusText("相手の許可を待っています…");
	}
	query("#match").onclick = (event) => {
		const session = state.current;

		if (
			!event.isTrusted ||
			session?.role !== "viewer" ||
			query("#match").hidden
		) {
			return;
		}

		matched(session).catch(() => {
			if (state.current === session) {
				finish("確認を送信できません。");
			}
		});
	};
	async function exchange(session, msg) {
		const { device, role } = session;

		if (msg.type === "hostKey" && role === "viewer") {
			if (msg.compare) {
				show(msg.code, true);
				statusText("相手の画面と確認コードを見比べてください。");
			} else {
				await matched(session);
			}
		} else if (msg.type === "viewerKey" && role === "host") {
			const { known, automatic, compare, code } = msg;
			query("#waiting").hidden = true;

			if (automatic) {
				return;
			}

			query("#identity").textContent = [
				session.email,
				session.name ? "申告名 " + session.name : "",
				device.id,
				device.key,
			]
				.filter(Boolean)
				.join(" · ");
			query("#forget").hidden = !known;
			query("#share").textContent = compare ? "一致して許可" : "接続を許可";

			if (compare) {
				show(code, false);
			}

			tray("request");
			query("#prompt").hidden = false;
			statusText("60秒以内に応答してください。");
		} else if (msg.type === "checked" && role === "host") {
			if (window.sandwichAndroid && state.current === session && msg.ready) {
				approve(session);
			}
		} else {
			throw Error();
		}
	}

	return exchange;
}
