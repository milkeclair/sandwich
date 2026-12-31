import type { Session } from "../sessionState";
import { countMove } from "./countMove";

export function queueMove(
	session: Pick<Session, "generation" | "frame" | "motion" | "metrics">,
	{ event, send }: { event: PointerEvent; send: (point: PointerEvent) => void },
) {
	if (session.motion) {
		countMove(session, "moveMerged");
	}

	session.motion = event;

	if (session.frame !== undefined) {
		return;
	}

	const generation = session.generation;
	function flush() {
		const latest = session.motion;
		session.motion = undefined;

		if (latest && session.generation === generation) {
			send(latest);
		}
	}

	function tick() {
		session.frame = session.motion ? requestAnimationFrame(tick) : undefined;
		flush();
	}

	// 初動を次の描画まで待つと、表示周期の分だけ操作が遅れる。
	const first = requestAnimationFrame(tick);
	session.frame = first;
	queueMicrotask(() => {
		if (session.frame === first) {
			flush();
		}
	});
}
