import { monitorIndex } from "../monitor/monitorIndex";
import { playMonitor } from "../monitor/playMonitor";
import { readFrames } from "../monitor/readFrames";
import type { Paint, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import type { Bridge } from "../sessionTypes";

import { activation } from "./activation";
import { painter } from "./paint";

type ReadOptions = {
	session: Pick<
		Session,
		| "header"
		| "screen"
		| "generation"
		| "playing"
		| "players"
		| "readers"
		| "metrics"
		| "lastDrawn"
		| "lastRefresh"
	>;
	index: number;
	track: MediaStreamTrack;
	paint: Paint;
	finish: Services["finish"];
};
type PlaybackOptions = {
	session: Pick<
		Session,
		| "header"
		| "screen"
		| "generation"
		| "playing"
		| "players"
		| "readers"
		| "metrics"
		| "lastDrawn"
		| "lastRefresh"
	>;
	index: number;
	track: MediaStreamTrack;
	paint: Paint;
	play: Services["play"];
};

function read(
	connection: Pick<Connection, "current">,
	{ session, index, track, paint, finish }: ReadOptions,
) {
	const failed = () => {
		if (connection.current === session) {
			finish("映像の読み取りが終了しました。");
		}
	};

	try {
		if (!window.MediaStreamTrackProcessor) {
			return failed();
		}

		const stream = new window.MediaStreamTrackProcessor({
			track,
			maxBufferSize: 1,
		});
		const reader = stream.readable.getReader();
		session.readers?.set(index, reader);
		readFrames(reader, (frame) =>
			paint(frame, { width: frame.displayWidth, height: frame.displayHeight }),
		).then(failed, failed);
	} catch {
		failed();
	}
}

function playback(
	connection: Pick<Connection, "current">,
	{ session, index, track, paint, play }: PlaybackOptions,
) {
	const player = document.createElement("video");
	player.playsInline = true;
	player.muted = true;
	player.srcObject = new MediaStream([track]);
	session.players?.set(index, player);
	const draw = (_time: number, meta: VideoFrameCallbackMetadata) => {
		if (session !== connection.current) {
			return;
		}

		player.requestVideoFrameCallback(draw);
		paint(player, {
			width: player.videoWidth,
			height: player.videoHeight,
			meta,
		});
	};
	player.requestVideoFrameCallback(draw);
	play(session);
}

export function display(
	connection: Pick<Connection, "current">,
	options: Readonly<
		{ bridge?: Bridge } & Pick<
			Services,
			| "video"
			| "monitor"
			| "fps"
			| "tray"
			| "request"
			| "finish"
			| "updateStats"
			| "restore"
		>
	>,
) {
	const { video, finish } = options;
	const activate = activation(connection, options);
	function watch(
		session: Pick<Session, "players" | "readers">,
		event: Pick<RTCTrackEvent, "track" | "streams">,
	) {
		const index = monitorIndex(event);

		if (
			index === null ||
			session.players?.has(index) ||
			session.readers?.has(index)
		) {
			return finish("映像トラックを確認できません。");
		}

		const { track } = event;

		const paint = painter(connection, {
			session,
			video,
			index,
			track,
			activate,
		});

		if (typeof window.MediaStreamTrackProcessor === "function") {
			read(connection, { session, index, track, paint, finish });
		} else {
			playback(connection, { session, index, track, paint, play });
		}
	}

	function play(
		session: Pick<
			Session,
			| "header"
			| "screen"
			| "generation"
			| "playing"
			| "players"
			| "readers"
			| "metrics"
			| "lastDrawn"
			| "lastRefresh"
		>,
	) {
		playMonitor(session, () => {
			if (connection.current === session) {
				finish("映像を再生できません。");
			}
		});
	}

	return { activate, watch, play };
}
