import { monitorIndex } from "../monitor/monitorIndex.mjs";
import { playMonitor } from "../monitor/playMonitor.mjs";
import { readFrames } from "../monitor/readFrames.mjs";
import { activation } from "./activation";
import { painter } from "./paint";

function read(connection, { session, index, track, paint, finish }) {
	const failed = () => {
		if (connection.current === session) {
			finish("映像の読み取りが終了しました。");
		}
	};
	try {
		const stream = new window.MediaStreamTrackProcessor({
			track,
			maxBufferSize: 1,
		});
		const reader = stream.readable.getReader();
		session.readers.set(index, reader);
		readFrames(reader, (frame) =>
			paint(frame, { width: frame.displayWidth, height: frame.displayHeight }),
		).then(failed, failed);
	} catch {
		failed();
	}
}

function playback(connection, { session, index, track, paint, play, handoff }) {
	const player = document.createElement("video");
	player.playsInline = true;
	player.muted = true;
	player.srcObject = new MediaStream([track]);
	session.players.set(index, player);
	const draw = (_time, meta) => {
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

	if (handoff) {
		const preview = () => {
			if (!session.active) {
				paint(player, { width: player.videoWidth, height: player.videoHeight });
			}
		};

		player.addEventListener("loadeddata", preview);
		player.addEventListener("timeupdate", preview);
	}

	play(session);
}

export function display(connection, options) {
	const { video, finish } = options;
	const activate = activation(connection, options);
	function watch(session, event) {
		const index = monitorIndex(event);

		if (
			index === null ||
			session.players.has(index) ||
			session.readers.has(index)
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
			playback(connection, {
				session,
				index,
				track,
				paint,
				play,
				handoff: options.handoff,
			});
		}
	}

	function play(session) {
		playMonitor(session, () => {
			if (connection.current === session) {
				finish("映像を再生できません。");
			}
		});
	}

	return { activate, watch, play };
}
