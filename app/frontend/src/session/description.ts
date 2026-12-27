import type { Session } from "../sessionState";

import { closeMessage } from "./closeMessage";
import { screenUnavailable } from "./screenUnavailable";

const reasons: Record<string, string> = {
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

export function description(session: Pick<Session, "role">, reason: string) {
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
