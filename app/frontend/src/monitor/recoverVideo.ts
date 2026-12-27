const freezeMs = 2000;
const retryMs = 3000;
const maxBuffered = 4096;

// 映像トラックだけが停止しても、操作経路は接続済みのままになり得る。
// 映像情報の受信を契機に、選択中のトラックの復旧を要求する。
type Display = { screen?: number; generation?: number };
type Watch = Display & {
	enabled?: boolean;
	channel?: {
		readyState: string;
		bufferedAmount: number;
		send: (message: string) => void;
	};
	header?: Display & { codec?: string };
};
type Recovery = {
	players?: ReadonlyMap<number, unknown>;
	readers?: ReadonlyMap<number, unknown>;
	lastDrawn?: number;
	lastRefresh?: number;
};

export function recoverVideo(
	session: Watch,
	{
		now,
		visible,
		playback,
	}: { now: number; visible: boolean; playback: Recovery },
) {
	const { channel, header, screen, generation } = session;
	const { lastDrawn, lastRefresh } = playback;

	if (
		!visible ||
		screen === undefined ||
		generation === undefined ||
		!session.enabled ||
		(header?.codec !== "VP9" && header?.codec !== "AV1") ||
		header.screen !== screen ||
		header.generation !== generation ||
		(!playback.players?.has(screen) && !playback.readers?.has(screen)) ||
		channel?.readyState !== "open" ||
		channel.bufferedAmount > maxBuffered ||
		lastDrawn === undefined ||
		now - lastDrawn < freezeMs ||
		(lastRefresh !== undefined && now - lastRefresh < retryMs)
	) {
		return;
	}

	channel.send(JSON.stringify({ kind: "refresh", screen, generation }));
	playback.lastRefresh = now;
}
