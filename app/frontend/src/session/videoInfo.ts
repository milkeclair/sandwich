import { recoverVideo } from "../monitor/recoverVideo";
import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { Header } from "../sessionTypes";
import { query } from "./query";
import { reportFrames } from "./reportFrames";

type VideoInfoOptions = {
	fps: Services["fps"];
	play: Services["play"];
	adapt: Services["adapt"];
	pulse: () => void;
};

const standardFps = 30;

const highFps = 60;

export function videoInfo(
	session: Pick<
		Session,
		| "channel"
		| "enabled"
		| "generation"
		| "header"
		| "lastDrawn"
		| "lastRefresh"
		| "metrics"
		| "players"
		| "playing"
		| "readers"
		| "rendering"
		| "screen"
	>,
	{ fps, play, adapt, pulse }: VideoInfoOptions,
) {
	return (header: Header) => {
		if (!Number.isFinite(header.encode)) {
			throw Error();
		}

		const isCurrent = header.generation === session.generation;

		if (isCurrent && (header.fps === standardFps || header.fps === highFps)) {
			if (session.screen !== header.screen) {
				return;
			}

			if (session.metrics) {
				session.metrics.source.host = header.metrics;
			}

			fps.value = String(header.fps);
			query("#rate").hidden = false;
			query("#quality").hidden = !Number.isInteger(header.limit);
		}

		// 最小化中はタイマーが遅れるため、ホストが約1秒ごとに送る映像情報にも応答する。
		pulse();

		if (isCurrent) {
			session.header = header;
			play(session);
			const now = performance.now();
			const visible = document.visibilityState === "visible";

			reportFrames(session, { now, visible: visible && document.hasFocus() });
			adapt(session, header);
			recoverVideo(session, {
				playback: session,
				now,
				visible,
			});
		}
	};
}
