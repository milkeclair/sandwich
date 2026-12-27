import { cancelMove } from "../pointer/cancelMove";
import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { DesktopEvent } from "../sessionTypes";
import { query } from "./query";
import { statusText } from "./status";

export function end(
	session: Session,
	{
		msg,
		retry,
		finish,
		video,
	}: {
		msg: Pick<DesktopEvent, "reason">;
		retry: Services["retry"];
		finish: Services["finish"];
		video: HTMLCanvasElement;
	},
) {
	if (session.channel?.readyState !== "open") {
		return;
	}

	if (
		msg.reason === "handoff" &&
		session.active &&
		(session.protocol === "vnc" || session.protocol === "physical-signin")
	) {
		return retry(session);
	}

	switch (msg.reason) {
		case "switching":
			return switching(session, video);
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

function switching(session: Session, video: HTMLCanvasElement) {
	session.enabled = false;
	session.desktop?.close();
	cancelMove(session);
	session.keys?.clear();
	session.drag = session.wheel = undefined;

	if (session.protocol !== "physical-signin") {
		video.hidden = true;
	}

	query("#tools").hidden = true;
	statusText("通常の画面共有に切り替えています…");
}
