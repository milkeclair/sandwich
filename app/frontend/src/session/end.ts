import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { DesktopEvent } from "../sessionTypes";

export function end(
	session: Pick<Session, "active" | "channel" | "protocol" | "system">,
	{
		msg,
		retry,
		finish,
	}: {
		msg: Pick<DesktopEvent, "reason">;
		retry: Services["retry"];
		finish: Services["finish"];
	},
) {
	if (session.channel?.readyState !== "open") {
		return;
	}

	if (
		msg.reason === "handoff" &&
		session.active &&
		session.protocol === "vnc"
	) {
		return retry(session);
	}

	switch (msg.reason) {
		case "certificate_name":
			return finish(
				"接続先の名前と証明書が一致しません。Windows側のRDP証明書を確認してください。",
			);
		case "certificate_issuer":
			return finish("この端末ではWindowsのRDP証明書の発行元を確認できません。");
		case "certificate_validity":
			return finish(
				"WindowsのRDP証明書が有効期間外です。証明書の期限とこの端末の日時を確認してください。",
			);
		case "certificate":
			return finish(`${session.system}の証明書を確認できません。`);
		case "login":
			return finish(`${session.system}の本人認証を完了できませんでした。`);
		default:
			return finish(`${session.system}の復旧接続が終了しました。`);
	}
}
