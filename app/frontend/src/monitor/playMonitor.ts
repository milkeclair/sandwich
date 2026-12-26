// WebKit は未選択の映像を再生待ちにすると、窓が隠れた時にその要求を中断する。
type Player = Pick<HTMLVideoElement, "play" | "pause">;
type Screen = { screen?: number; generation?: number };
type Selection = Screen & {
	header?: Screen;
	players?: Map<number, Player>;
	playing?: Player;
};
export function playMonitor(session: Selection, failed: () => void) {
	const { screen, generation, header } = session;

	if (
		screen === undefined ||
		!header ||
		header.screen !== screen ||
		header?.generation !== generation
	) {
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
