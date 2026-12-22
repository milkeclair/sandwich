import { monitorIndex, playMonitor, readFrames } from "../monitor.mjs";
import { enableInput } from "./enableInput";
import { query } from "./query";
import { showPartner } from "./showPartner";
import { statusText } from "./status";

export function display(
	state,
	{ video, monitor, fps, tray, request, finish, updateStats, restore },
) {
	async function register(session, screen, count) {
		session.registering = true;
		const generation = session.generation;
		let result;
		try {
			result = await request("register", session.device, undefined, undefined, {
				local: session.nonce,
			});
		} catch {
			if (session === state.current) {
				finish("端末を登録できません。");
			}

			return;
		}

		if (session !== state.current) {
			return;
		}

		session.settings = result?.video;
		session.registered = true;
		session.registering = false;

		if (session.generation === generation && session.screen === screen) {
			enable(session, screen, count);
		}
	}

	function activate(session, screen, count) {
		if (
			session.enabled ||
			session.registering ||
			session.channel.readyState !== "open"
		) {
			return;
		}

		if (session.registered) {
			enable(session, screen, count);
		} else {
			void register(session, screen, count);
		}
	}

	function enable(session, screen, count) {
		if (session.channel.readyState !== "open") {
			return;
		}

		try {
			session.channel.send(
				JSON.stringify({
					kind: "shown",
					screen,
					generation: session.generation,
				}),
			);
		} catch {
			return finish("操作経路が切断されました。");
		}

		if (!session.active) {
			showPartner(session);
		}

		if (!monitor.options.length) {
			for (let i = 0; i < count; i++) {
				monitor.add(new Option(String(i + 1), String(i)));
			}
		}

		monitor.value = String(screen);
		query("#resolution").disabled = false;
		monitor.disabled = false;
		fps.disabled = false;
		session.active = true;
		enableInput(session);
		tray("viewing");
		updateStats(session);
		clearTimeout(session.timer);
		video.hidden = query("#tools").hidden = false;
		query("#size").textContent = video.width + " × " + video.height;
		statusText("操作中");
		video.focus();

		if (session.settings) {
			const settings = session.settings;
			session.settings = undefined;
			restore(session, settings);
		}
	}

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
		const paint = (image, width, height, meta) => {
			if (session !== state.current || !width || !height) {
				return;
			}

			const header = session.header;

			if (
				!header ||
				session.screen !== index ||
				header.screen !== index ||
				header.generation !== session.generation ||
				(header.width !== undefined &&
					(header.width !== width || header.height !== height))
			) {
				return;
			}

			if (video.width !== width || video.height !== height) {
				video.width = width;
				video.height = height;
			}

			video.getContext("2d").drawImage(image, 0, 0);

			if (session.metrics) {
				const metrics = session.metrics;
				metrics.counters.frames++;
				metrics.source.track = track.id;
				metrics.counters.encode =
					header.encode < 0 ? undefined : header.encode / 1000;

				if (meta) {
					metrics.present(meta.presentedFrames);

					if (Number.isFinite(meta.processingDuration)) {
						metrics.counters.decoded++;
						metrics.counters.decode += meta.processingDuration * 1000;
					}
				}
			}

			activate(session, index, header.count);
		};

		if (typeof window.MediaStreamTrackProcessor === "function") {
			const failed = () => {
				if (state.current === session) {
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
					paint(frame, frame.displayWidth, frame.displayHeight),
				).then(failed, failed);
			} catch {
				failed();
			}

			return;
		}

		const player = document.createElement("video");
		player.playsInline = true;
		player.muted = true;
		player.srcObject = new MediaStream([track]);
		session.players.set(index, player);
		const draw = (_, meta) => {
			if (session !== state.current) {
				return;
			}

			player.requestVideoFrameCallback(draw);
			paint(player, player.videoWidth, player.videoHeight, meta);
		};
		player.requestVideoFrameCallback(draw);
		play(session);
	}

	function play(session) {
		playMonitor(session, () => {
			if (state.current === session) {
				finish("映像を再生できません。");
			}
		});
	}

	return { activate, watch, play };
}
