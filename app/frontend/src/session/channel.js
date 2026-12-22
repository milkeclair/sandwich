import { closeMessage } from "./closeMessage";
import { query } from "./query";

const pulseMs = 900;
const monitorLimit = 64;
const standardFps = 30;
const highFps = 60;
const frameLimit = 16_777_216;

const microsecondsPerMs = 1000;

export function channel(
	state,
	{ token, platform, video, fps, adapt, activate, play, retry, finish },
) {
	function receive(session, channel) {
		if (!session.device) {
			return finish("接続相手を確認できません。");
		}

		session.channel = channel;
		function pulse() {
			if (state.current === session && channel.readyState === "open") {
				channel.send('{"kind":"alive"}');
			}
		}

		if (platform === "darwin" && token) {
			window.sandwichPulse = pulse;
		}

		session.pulse = setInterval(pulse, pulseMs);
		session.generation = 1;
		session.screen = 0;
		channel.binaryType = "arraybuffer";
		channel.onclose = () => {
			if (state.current !== session) {
				return;
			}

			if (session.active || session.resume) {
				retry(session, "disconnected");
			} else {
				finish(closeMessage(session, "操作経路が切断されました。"));
			}
		};
		let header,
			data,
			offset,
			serial = 0,
			painted = 0;
		channel.onmessage = async (e) => {
			if (state.current !== session) {
				return;
			}

			try {
				if (typeof e.data === "string") {
					header = JSON.parse(e.data);

					if (header.stop === true) {
						if (header.expired === true) {
							return session.halt("expired");
						}

						return finish(closeMessage(session, "相手が切断しました。"));
					}

					if (header.lost === true) {
						return retry(session);
					}

					if (header.video === 1) {
						if (
							!Number.isInteger(header.count) ||
							header.count < 1 ||
							header.count > monitorLimit ||
							!Number.isFinite(header.encode)
						) {
							throw Error();
						}

						if (
							header.generation === session.generation &&
							(header.fps === standardFps || header.fps === highFps)
						) {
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

						if (header.generation !== session.generation) {
							return;
						}

						session.header = header;
						play(session);
						adapt(session, header);

						return;
					}

					if (
						!Number.isInteger(header.size) ||
						header.size < 1 ||
						header.size > frameLimit ||
						!Number.isInteger(header.count) ||
						header.count < 1 ||
						header.count > monitorLimit
					) {
						throw Error();
					}

					data = new Uint8Array(header.size);
					offset = 0;

					return;
				}

				data.set(new Uint8Array(e.data), offset);
				offset += e.data.byteLength;

				if (offset !== data.length) {
					return;
				}

				const { generation, screen, count } = header;

				if (session.generation !== generation || session.screen !== screen) {
					return;
				}

				const number = ++serial;
				const started = performance.now();
				const encoding = header.encode;
				const bitmap = await createImageBitmap(
					new Blob([data], { type: "image/jpeg" }),
				);
				try {
					if (
						state.current !== session ||
						session.generation !== generation ||
						number <= painted
					) {
						return;
					}

					if (session.metrics) {
						const metrics = session.metrics;
						metrics.counters.received += number - painted;
						metrics.counters.frames++;
						metrics.counters.decoded++;
						metrics.counters.decode += performance.now() - started;

						if (Number.isFinite(encoding)) {
							metrics.counters.encode = encoding / microsecondsPerMs;
						}
					}

					painted = number;

					if (video.width !== bitmap.width || video.height !== bitmap.height) {
						video.width = bitmap.width;
						video.height = bitmap.height;
					}

					video.getContext("2d").drawImage(bitmap, 0, 0);
					activate(session, { screen, count });
				} finally {
					bitmap.close();
				}
			} catch {
				if (state.current === session) {
					finish("画面の受信に失敗しました。");
				}
			}
		};
	}

	return receive;
}
