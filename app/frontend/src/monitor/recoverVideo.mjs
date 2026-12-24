const freezeMs = 2000;
const retryMs = 3000;
const maxBuffered = 4096;

// 映像トラックだけが停止しても、操作経路は接続済みのままになり得る。
// 映像情報の受信を契機に、選択中のトラックの復旧を要求する。
export function recoverVideo(session, { now, visible }) {
	const { channel, header, screen, generation, lastDrawn, lastRefresh } =
		session;

	if (
		!visible ||
		!session.enabled ||
		header?.codec !== "VP9" ||
		header.screen !== screen ||
		header.generation !== generation ||
		(!session.players?.has(screen) && !session.readers?.has(screen)) ||
		channel?.readyState !== "open" ||
		channel.bufferedAmount > maxBuffered ||
		lastDrawn === undefined ||
		now - lastDrawn < freezeMs ||
		(lastRefresh !== undefined && now - lastRefresh < retryMs)
	) {
		return;
	}

	channel.send(JSON.stringify({ kind: "refresh", screen, generation }));
	session.lastRefresh = now;
}
