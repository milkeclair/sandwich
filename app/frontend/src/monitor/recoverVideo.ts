const freezeMs = 500;
const retryMs = 1000;
const maxBuffered = 4096;

// 映像トラックだけが停止しても、操作経路は接続済みのままになり得る。
// 映像通知と生存確認の両方から呼ぶので、直近の要求時刻を共有する。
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
	metrics?: { source: { refreshes?: number } };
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

	if (playback.metrics) {
		const source = playback.metrics.source;
		source.refreshes = (source.refreshes ?? 0) + 1;
	}
}
