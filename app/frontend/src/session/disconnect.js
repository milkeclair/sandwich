import { record } from "../Diagnostics";
import { closeMessage } from "./closeMessage";
import { query } from "./query";
import { screenUnavailable } from "./screenUnavailable";
import { statusText } from "./status";

const reasons = {
	mismatch: "直前の端末と一致しないため再接続を中止しました。",
	unsupported: "端末登録の確認に対応した仲介サーバーに更新してください。",
	storage:
		"端末の認証情報を読み書きできません。鍵保管と保存先を確認してください。",
	in_use: "別のSandwichがこの端末の受信を管理しています。",
	busy: "接続先は現在使用中です。",
	limited: "接続回数の上限に達しました。しばらく待ってから再試行してください。",
	denied:
		"仲介先へのアクセスが拒否されました。接続先とアクセス設定を確認してください。",
	login: "本人確認を完了できませんでした。もう一度お試しください。",
	timeout: "承認の期限が切れました。",
	approval_required:
		"接続先で承認が必要です。相手が応答できるときに接続してください。",
	screen_unavailable: screenUnavailable,
	rejected: "接続が拒否されました。",
};

function description(session, reason) {
	if (reason === "ended") {
		return closeMessage(session, "相手が切断しました。");
	}

	if (reason === "unavailable") {
		return session.role === "host"
			? "受信を開始できません。仲介サーバーとアプリのバージョンを確認してください。"
			: "接続先を確認できません。相手の端末IDと「受付中」の表示を確認してください。";
	}

	return (
		reasons[reason] ||
		"接続できません。IDと受信状態を確認し、再読み込みしてください。"
	);
}

function terminal(session, { reason, finish, restart }) {
	const { role } = session;

	if (
		role === "host" &&
		session.pending &&
		!session.token &&
		["ended", "timeout", "approval_required", "screen_unavailable"].includes(
			reason,
		)
	) {
		// 仲介先は承認待ちの取り消しでも両端のWebSocketを閉じる。古い許可要求は引き継がない。
		if (reason === "timeout") {
			record(reasons.timeout, "エラー");
		}

		finish("受付を再開しています…", { pause: true });
		restart();

		return;
	}

	finish(description(session, reason), {
		// 発信の本人確認が時間切れでも、登録済み端末の受信は端末鍵で再開できる。
		pause:
			(role === "host" && reason === "login") ||
			["denied", "storage", "in_use", "limited", "unsupported"].includes(
				reason,
			),
		level: reason === "ended" ? undefined : "エラー",
	});
}

function interrupted(session, { reason, finish, retry, waitOnline, restart }) {
	const { role, resume } = session;
	// 手動切断でも仲介側の終了通知が先に届くため、操作の終了は端末間の通信で判断する。
	const connected = session.active || session.sharing;

	if (connected && reason === "ended") {
		record("仲介用の通信が終了しました。", "情報");

		return;
	}

	if (connected && ["failed", "unavailable"].includes(reason)) {
		statusText(
			"仲介サーバーとの通信が途切れました。端末間の接続は継続中です。",
		);

		return;
	}

	if (
		resume &&
		(["unavailable", "failed", "busy"].includes(reason) ||
			(resume.desktopOnly && reason === "screen_unavailable"))
	) {
		return retry(session, reason);
	}

	if (
		role === "host" &&
		!session.device &&
		reason === "failed" &&
		!navigator.onLine
	) {
		// 再試行を使い切った後はタイマーを張り直さず、回線の復帰だけを待つ。
		finish("仲介先との通信に失敗しました。", {
			pause: true,
			level: "エラー",
		});

		return waitOnline();
	}

	return terminal(session, { reason, finish, restart });
}

function unregistered(connection, { role, finish }) {
	connection.listening = false;
	finish("本人確認したアカウントにこの端末を登録してください。", {
		pause: true,
	});
	connection.enrollment = role;
	query("#enroll").textContent =
		role === "host" ? "受信用にこの端末を登録" : "この端末を登録";
	query("#enroll").hidden = false;
}

function needsVerification(role, reason) {
	return role === "host" && ["denied", "revoked"].includes(reason);
}

export function disconnect(
	connection,
	{ session, finish, retry, waitOnline, restart },
) {
	const { role } = session;

	return ({ reason }) => {
		if (connection.current !== session) {
			return;
		}

		if (role === "host" && reason === "viewer_revoked") {
			return session.viewerRevoked();
		}

		if (reason === "paused") {
			connection.listening = false;

			return finish("受信を停止しました。", { pause: true });
		}

		if (reason === "unregistered") {
			return unregistered(connection, { role, finish });
		}

		if (needsVerification(role, reason)) {
			query("#verifyHost").hidden = false;
		}

		if (reason === "revoked" || reason === "expired") {
			return session.halt(reason);
		}

		return interrupted(session, { reason, finish, retry, waitOnline, restart });
	};
}
