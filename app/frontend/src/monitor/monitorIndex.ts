const maxMonitors = 64;

// WebKitは受信時にtrack.idを再生成するため、送信側が画面ごとに付けたストリームIDを使う。
export function monitorIndex({
	track,
	streams,
}: {
	track: { kind: string };
	streams: readonly { id: string }[];
}) {
	if (track.kind !== "video" || streams.length !== 1) {
		return null;
	}

	const match = /^desktop-(0|[1-9][0-9]?)$/.exec(streams[0].id);

	if (!match) {
		return null;
	}

	const index = Number(match[1]);

	return index < maxMonitors ? index : null;
}
