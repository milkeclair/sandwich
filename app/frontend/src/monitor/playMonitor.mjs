// WebKit は未選択の映像を再生待ちにすると、窓が隠れた時にその要求を中断する。
export function playMonitor(session, failed) {
	const { screen, generation, header } = session;

	if (header?.screen !== screen || header?.generation !== generation) {
		return;
	}

	const player = session.players?.get(screen);

	if (!player || player === session.playing) {
		return;
	}

	session.playing?.pause();
	session.playing = player;
	player.play().catch(() => {
		if (session.generation === generation && session.playing === player) {
			failed();
		}
	});
}
