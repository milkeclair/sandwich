export function closeMessage(session, message) {
	if (session.role === "host" && session.blockReason) {
		return session.blockReason;
	}

	if (session.role === "viewer" && session.channel && !session.active) {
		return "画面が表示される前に接続が終了しました。接続先で画面共有の権限とロック状態を確認してください。";
	}

	return message;
}
