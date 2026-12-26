import { receivePreview } from "../monitor/receivePreview";
import { recoverVideo } from "../monitor/recoverVideo";
import { closeMessage } from "./closeMessage";
import { observeRoute } from "./observeRoute";
import { pictures } from "./pictures";
import { query } from "./query";

const pulseMs = 900;
const monitorLimit = 64;
const standardFps = 30;
const highFps = 60;

function videoInfo(session, { fps, play, adapt, pulse }) {
	return (header) => {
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
			adapt(session, header);
			recoverVideo(session, {
				playback: session,
				now: performance.now(),
				visible: document.visibilityState === "visible" && document.hasFocus(),
			});
		}
	};
}

function accept(session, { finish, retry, info, begin }) {
	return (header) => {
		if (header.stop === true) {
			if (header.expired === true) {
				return session.halt("expired");
			}

			return finish(closeMessage(session, "相手が切断しました。"));
		}

		if (header.lost === true) {
			return retry(session);
		}

		if (
			!Number.isInteger(header.count) ||
			header.count < 1 ||
			header.count > monitorLimit
		) {
			throw Error();
		}

		readDisplay(session, header);

		if (header.video === 1) {
			info(header);
		} else {
			begin(header);
		}
	};
}

function messages(connection, { session, pulse, options }) {
	const { video, activate, finish, retry } = options;
	const { begin, append } = pictures(connection, { session, video, activate });
	const info = videoInfo(session, { ...options, pulse });
	const handle = accept(session, { finish, retry, info, begin });

	return async (event) => {
		if (connection.current !== session) {
			return;
		}

		try {
			if (typeof event.data === "string") {
				const header = JSON.parse(event.data);

				if (header?.previewId !== undefined) {
					return receivePreview(session, { header, length: event.data.length });
				}

				return handle(header);
			}

			await append(event.data);
		} catch {
			if (connection.current === session) {
				finish("画面の受信に失敗しました。");
			}
		}
	};
}

export function channel(connection, options) {
	const { token, platform, finish, retry } = options;

	return function receive(session, wire) {
		if (!session.device) {
			return finish("接続相手を確認できません。");
		}

		session.channel = wire;
		function pulse() {
			if (connection.current === session && wire.readyState === "open") {
				wire.send('{"kind":"alive"}');
			}
		}

		if (platform === "darwin" && token) {
			window.sandwichPulse = pulse;
		}

		session.pulse = setInterval(pulse, pulseMs);
		session.generation = 1;
		session.screen = 0;
		wire.binaryType = "arraybuffer";
		wire.onclose = () => {
			if (connection.current !== session) {
				return;
			}

			if (session.active || session.resume) {
				retry(session, "disconnected");
			} else {
				finish(closeMessage(session, "操作経路が切断されました。"));
			}
		};
		wire.onmessage = messages(connection, { session, pulse, options });
	};
}

function readDisplay(session, header) {
	if (
		header.screen === session.screen &&
		header.generation === session.generation
	) {
		observeRoute(session, header.route);
		session.count = header.count;
		session.fineWheel = header.fineWheel === true;
		session.edges =
			Array.isArray(header.edges) && header.edges.length < header.count
				? header.edges
				: [];
	}
}
