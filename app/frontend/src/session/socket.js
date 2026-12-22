import { record } from "../Diagnostics";
import { identifier } from "../identifier";
import { connect as signal } from "../signaling";
import { closeMessage } from "./closeMessage";
import { query } from "./query";
import { screenUnavailable } from "./screenUnavailable";
import { statusText } from "./status";

export function socket(
	state,
	{ bridge, tray, retry, finish, listen, waitOnline },
) {
	function start(role, id, resume, verify = false) {
		if (state.current) {
			return;
		}

		query("#enroll").hidden = true;
		query("#verifyHost").hidden = true;
		const nonce = role === "viewer" ? identifier() : undefined;
		const ws = signal(bridge, {
			path: "/v2/" + role + "/" + id,
			login() {
				session.login = true;
				statusText("標準ブラウザで本人確認を完了してください。");
			},
			shouldVerify: verify,
			target: {
				name: role === "host" ? query("#nickname").value.trim() : "",
				expected: resume?.device,
				local: nonce,
				isDesktopOnly: resume?.desktopOnly,
			},
		});
		const session = { ws, role, resume, nonce };
		session.halt = (reason) => {
			if (state.current !== session) {
				return;
			}

			const pause = reason !== "expired";

			if (pause) {
				state.listening = false;
			}

			session.stop = '{"kind":"stop","expired":true}';
			const text =
				reason === "revoked"
					? "端末の登録が失効したため接続を終了しました。"
					: "端末登録を確認できないため接続を終了しました。";
			finish(text, { pause, level: "エラー" });
		};
		session.viewerRevoked = () => {
			if (state.current !== session) {
				return;
			}

			session.stop = '{"kind":"stop","expired":true}';
			finish("操作側の端末登録が失効したため共有を終了しました。");
		};
		state.current = session;
		tray(resume ? "resuming" : role === "host" ? "starting" : "connecting");
		query("#home").hidden = true;
		query("#end").hidden = false;
		statusText("接続中…");
		ws.events.onretry = (seconds) => {
			if (state.current !== session) {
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
			statusText("受信を一時停止しました。" + seconds + "秒後に再試行します。");
		};
		ws.events.onopen = () => {
			if (!document.hidden) {
				session.login = false;
			}

			if (state.current === session && role === "viewer") {
				statusText("承認を待っています…");
			}
		};
		ws.events.onclose = (e) => {
			if (state.current !== session) {
				return;
			}

			if (role === "host" && e.reason === "viewer_revoked") {
				return session.viewerRevoked();
			}

			if (e.reason === "paused") {
				state.listening = false;

				return finish("受信を停止しました。", { pause: true });
			}

			if (e.reason === "unregistered") {
				state.listening = false;
				finish("本人確認したアカウントにこの端末を登録してください。", {
					pause: true,
				});
				state.enrollment = role;
				query("#enroll").textContent =
					role === "host" ? "受信用にこの端末を登録" : "この端末を登録";
				query("#enroll").hidden = false;

				return;
			}

			if (
				role === "host" &&
				(e.reason === "denied" || e.reason === "revoked")
			) {
				query("#verifyHost").hidden = false;
			}

			if (e.reason === "revoked" || e.reason === "expired") {
				return session.halt(e.reason);
			}
			// 手動切断でも仲介側の終了通知が先に届くため、操作の終了は端末間の通信で判断する。

			const connected = session.active || session.sharing;

			if (connected && e.reason === "ended") {
				record("仲介用の通信が終了しました。", "情報");

				return;
			}

			if (connected && ["failed", "unavailable"].includes(e.reason)) {
				statusText(
					"仲介サーバーとの通信が途切れました。端末間の接続は継続中です。",
				);

				return;
			}

			if (
				resume &&
				(["unavailable", "failed", "busy"].includes(e.reason) ||
					(resume.desktopOnly && e.reason === "screen_unavailable"))
			) {
				return retry(session, e.reason);
			}

			if (
				role === "host" &&
				!session.device &&
				e.reason === "failed" &&
				!navigator.onLine
			) {
				// 再試行を使い切った後はタイマーを張り直さず、回線の復帰だけを待つ。
				finish("仲介先との通信に失敗しました。", {
					pause: true,
					level: "エラー",
				});

				return waitOnline();
			}

			const reasons = {
				mismatch: "直前の端末と一致しないため再接続を中止しました。",
				unsupported: "端末登録の確認に対応した仲介サーバーに更新してください。",
				storage:
					"端末の認証情報を読み書きできません。鍵保管と保存先を確認してください。",
				in_use: "別のSandwichがこの端末の受信を管理しています。",
				busy: "接続先は現在使用中です。",
				unavailable:
					role === "host"
						? "受信を開始できません。仲介サーバーとアプリのバージョンを確認してください。"
						: "接続先を確認できません。相手の端末IDと「受付中」の表示を確認してください。",
				limited:
					"接続回数の上限に達しました。しばらく待ってから再試行してください。",
				denied:
					"仲介先へのアクセスが拒否されました。接続先とアクセス設定を確認してください。",
				login: "本人確認を完了できませんでした。もう一度お試しください。",
				timeout: "承認の期限が切れました。",
				approval_required:
					"接続先で承認が必要です。相手が応答できるときに接続してください。",
				screen_unavailable: screenUnavailable,
				rejected: "接続が拒否されました。",
				ended: closeMessage(session, "相手が切断しました。"),
			};

			if (
				role === "host" &&
				session.pending &&
				!session.token &&
				[
					"ended",
					"timeout",
					"approval_required",
					"screen_unavailable",
				].includes(e.reason)
			) {
				// 仲介先は承認待ちの取り消しでも両端のWebSocketを閉じる。古い許可要求は引き継がない。
				if (e.reason === "timeout") {
					record(reasons.timeout, "エラー");
				}

				finish("受付を再開しています…", { pause: true });
				start("host", id, resume);

				return;
			}

			finish(
				reasons[e.reason] ||
					"接続できません。IDと受信状態を確認し、再読み込みしてください。",
				{
					// 発信の本人確認が時間切れでも、登録済み端末の受信は端末鍵で再開できる。
					pause:
						(role === "host" && e.reason === "login") ||
						["denied", "storage", "in_use", "limited", "unsupported"].includes(
							e.reason,
						),
					level: e.reason === "ended" ? undefined : "エラー",
				},
			);
		};
		listen(session, id);
	}

	return start;
}
