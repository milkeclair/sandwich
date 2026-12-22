import { record } from "../Diagnostics";
export const $ = (s) => document.querySelector(s);

export const screenUnavailable =
	"接続先で共有できる画面がありません。ログイン状態と画面ロックを確認してください。";

export function parseID(value) {
	const text = value.trim().toUpperCase();
	const match =
		/^([ABCDEFGHJKMNPQRT]{4})-?([ABCDEFGHJKMNPQRT]{4})-?([ABCDEFGHJKMNPQRT]{4})$/.exec(
			text,
		);

	return match ? match.slice(1).join("-") : null;
}

export function closeMessage(session, message) {
	if (session.role === "host" && session.blockReason) {
		return session.blockReason;
	}

	if (session.role === "viewer" && session.channel && !session.active) {
		return "画面が表示される前に接続が終了しました。接続先で画面共有の権限とロック状態を確認してください。";
	}

	return message;
}

export function statusText(text, level) {
	record(text, level);
	$("#status").textContent = text;
}

export function showPartner(session) {
	$("#remote").textContent = [
		session.email,
		session.device.id,
		"画面共有・遠隔操作",
	]
		.filter(Boolean)
		.join(" · ");
	$("#partner").hidden = false;
}
