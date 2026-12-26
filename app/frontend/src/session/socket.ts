import { identifier } from "../identifier";
import type { Services, Target } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

import { connect as signal } from "../signaling";
import { disconnect } from "./disconnect";
import { query } from "./query";
import { statusText } from "./status";
import { trayMode } from "./trayMode";

type SocketOptions = Pick<
	Services,
	"bridge" | "finish" | "listen" | "retry" | "tray" | "waitOnline"
>;

function expiration(
	connection: Pick<Connection, "current" | "listening">,
	{ session, finish }: { session: Session; finish: Services["finish"] },
) {
	session.halt = (reason) => {
		if (connection.current !== session) {
			return;
		}

		const pause = reason !== "expired";

		if (pause) {
			connection.listening = false;
		}

		session.stop = '{"kind":"stop","expired":true}';
		const text =
			reason === "revoked"
				? "端末の登録が失効したため接続を終了しました。"
				: "端末登録を確認できないため接続を終了しました。";
		finish(text, { pause, level: "エラー" });
	};
	session.viewerRevoked = () => {
		if (connection.current !== session) {
			return;
		}

		session.stop = '{"kind":"stop","expired":true}';
		finish("操作側の端末登録が失効したため共有を終了しました。");
	};
}

function progress(
	connection: Pick<Connection, "current">,
	{ session, tray }: { session: Session; tray: Services["tray"] },
) {
	const { role, resume, ws } = session;

	if (!ws) {
		return;
	}

	ws.events.onretry = (seconds) => {
		if (connection.current !== session) {
			return;
		}

		// 次の受付で待機期限を設定し直すため、以前の期限で共有中の相手を切断しない。

		clearTimeout(session.wait);
		session.nonce = undefined;
		delete session.challenge;
		tray(resume ? "resuming" : "starting");
		session.waiting = false;
		query("#home").hidden = true;
		query("#waiting").hidden = true;
		statusText(`受信を一時停止しました。${seconds}秒後に再試行します。`);
	};
	ws.events.onopen = () => {
		if (!document.hidden) {
			session.login = false;
		}

		if (connection.current === session && role === "viewer") {
			statusText("承認を待っています…");
		}
	};
}

export function socket(
	connection: Pick<Connection, "current">,
	{ bridge, tray, retry, finish, listen, waitOnline }: SocketOptions,
) {
	return function start(
		role: string,
		{ id, resume, shouldVerify = false }: Target & { id: string },
	) {
		if (connection.current) {
			return;
		}

		query("#enroll").hidden = true;
		query("#verifyHost").hidden = true;
		const nonce = role === "viewer" ? identifier() : undefined;
		const ws = signal(bridge, {
			path: `/v2/${role}/${id}`,
			login() {
				session.login = true;
				statusText("標準ブラウザで本人確認を完了してください。");
			},
			shouldVerify,
			target: {
				expected: resume?.device,
				local: nonce,
			},
		});
		const session: Session = { ws, role, resume, nonce };

		expiration(connection, { session, finish });
		connection.current = session;
		tray(trayMode(role, resume));
		query("#home").hidden = true;
		query("#end").hidden = false;
		statusText("接続中…");
		progress(connection, { session, tray });
		ws.events.onclose = disconnect(connection, {
			session,
			finish,
			retry,
			waitOnline,
			restart: () => start("host", { id, resume }),
		});
		listen(session, id);
	};
}
