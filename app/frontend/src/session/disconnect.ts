import { record } from "../record";
import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { description } from "./description";
import { query } from "./query";
import { statusText } from "./status";

type InterruptedOptions = {
	reason: string;
	finish: Services["finish"];
	retry: Services["retry"];
	waitOnline: Services["waitOnline"];
	restart: () => void;
};

type DisconnectOptions = {
	session: Session;
	finish: Services["finish"];
	retry: Services["retry"];
	waitOnline: Services["waitOnline"];
	restart: () => void;
};

function terminal(
	session: Pick<Session, "pending" | "role" | "token">,
	{
		reason,
		finish,
		restart,
	}: { reason: string; finish: Services["finish"]; restart: () => void },
) {
	const { role } = session;

	if (!role) {
		throw Error();
	}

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
			record(description(session, reason), "エラー");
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

function interrupted(
	session: Pick<Session, "active" | "device" | "resume" | "role" | "sharing">,
	{ reason, finish, retry, waitOnline, restart }: InterruptedOptions,
) {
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
		["unavailable", "failed", "busy", "screen_unavailable"].includes(reason)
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

function unregistered(
	connection: Pick<Connection, "enrollment" | "listening">,
	{ role, finish }: { role: string; finish: Services["finish"] },
) {
	connection.listening = false;
	finish("本人確認したアカウントにこの端末を登録してください。", {
		pause: true,
	});
	connection.enrollment = role;
	query("#enroll").textContent =
		role === "host" ? "受信用にこの端末を登録" : "この端末を登録";
	query("#enroll").hidden = false;
}

function needsVerification(role: string, reason: string) {
	return role === "host" && ["denied", "revoked"].includes(reason);
}

export function disconnect(
	connection: Pick<Connection, "current" | "listening">,
	{ session, finish, retry, waitOnline, restart }: DisconnectOptions,
) {
	const { role } = session;

	if (!role) {
		throw Error();
	}

	return ({ reason }: { reason: string }) => {
		if (connection.current !== session) {
			return;
		}

		if (role === "host" && reason === "viewer_revoked") {
			return session.viewerRevoked?.();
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
			return session.halt?.(reason);
		}

		return interrupted(session, { reason, finish, retry, waitOnline, restart });
	};
}
