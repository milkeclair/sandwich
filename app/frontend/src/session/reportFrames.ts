import type { Session } from "../sessionState";

const second = 1000;
const limit = 4096;

export function reportFrames(
	session: Pick<
		Session,
		| "channel"
		| "enabled"
		| "screen"
		| "generation"
		| "rendering"
		| "players"
		| "readers"
	>,
	{ now, visible }: { now: number; visible: boolean },
) {
	const { channel, screen, generation, rendering } = session;

	if (
		!visible ||
		!session.enabled ||
		screen === undefined ||
		generation === undefined ||
		(!session.players?.has(screen) && !session.readers?.has(screen)) ||
		channel?.readyState !== "open" ||
		channel.bufferedAmount > limit
	) {
		session.rendering = undefined;

		return;
	}

	session.rendering = { screen, generation, start: now, count: 0 };

	if (
		!rendering ||
		rendering.screen !== screen ||
		rendering.generation !== generation
	) {
		return;
	}

	const elapsed = now - rendering.start;

	if (elapsed < second / 2 || elapsed >= second * 2) {
		return;
	}

	const fps = Math.round((rendering.count * second) / elapsed);
	channel.send(JSON.stringify({ kind: "playback", screen, generation, fps }));
}
