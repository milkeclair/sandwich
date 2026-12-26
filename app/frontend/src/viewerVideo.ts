/// <reference lib="es2026.typedarrays" />
import { timeline } from "./frames.mjs";
import { headers } from "./viewerHeader";
import type { Media } from "./viewerTypes";

const microseconds = 1000;
const profileMask = 0xfc;
const profileZero = 0x80;
const syncCode = Array.from("\x49\x83\x42", (byte) => byte.charCodeAt(0));
const payload = "data" satisfies keyof EncodedVideoChunkInit;

type Queue = {
	decoder?: VideoDecoder;
	pending: number;
	frames: ReturnType<typeof timeline>;
	latest?: VideoFrame;
	animation: number;
};
type Output = {
	decoded: Media["decoded"];
	draw: Media["draw"];
	notify: (raw: string) => void;
	painted: () => void;
	failed: () => void;
};
type Packet = { screen: number; codec: string; value: string };

function chunk(
	bytes: Uint8Array<ArrayBuffer>,
	{ key, timestamp }: { key: boolean; timestamp: number },
) {
	return new EncodedVideoChunk({
		type: key ? "key" : "delta",
		timestamp,
		[payload]: bytes,
	});
}

function playback(
	queue: Queue,
	{
		current,
		draw,
		decoded,
	}: { current: { screen: number; generation: number } } & Pick<
		Media,
		"draw" | "decoded"
	>,
) {
	function paint() {
		queue.animation = 0;

		if (!queue.latest) {
			return;
		}

		const frame = queue.latest;
		queue.latest = undefined;
		queue.animation = requestAnimationFrame(paint);
		try {
			draw(frame, { ...current });
		} finally {
			frame.close();
		}
	}

	return (frame: VideoFrame) => {
		const received = queue.frames.decoded(frame.timestamp);

		if (!received) {
			frame.close();

			return;
		}

		decoded({
			...current,
			replaced: queue.latest !== undefined,
			elapsed: Math.max(0, performance.now() - frame.timestamp / microseconds),
		});
		queue.latest?.close();
		queue.latest = frame;

		if (!queue.animation) {
			paint();
		}
	};
}

function start(
	queue: Pick<Queue, "decoder">,
	{
		show,
		failed,
		acknowledge,
	}: {
		show: (frame: VideoFrame) => void;
		failed: () => void;
		acknowledge: () => void;
	},
) {
	const instance: VideoDecoder = new VideoDecoder({
		output(frame) {
			if (queue.decoder !== instance) {
				frame.close();

				return;
			}

			show(frame);
		},
		error() {
			if (queue.decoder === instance) {
				failed();
			}
		},
	});
	instance.ondequeue = acknowledge;
	queue.decoder = instance;
	instance.configure({ codec: "vp09.00.41.08", optimizeForLatency: true });

	return instance;
}

function release(queue: Queue) {
	cancelAnimationFrame(queue.animation);
	queue.animation = 0;
	queue.latest?.close();
	queue.latest = undefined;
	const { decoder } = queue;
	queue.decoder = undefined;

	if (decoder && decoder.state !== "closed") {
		decoder.close();
	}

	queue.frames = timeline();
}

export function video(
	{ draw, decoded, notify, painted, failed }: Output,
	refresh: (screen: number) => void,
) {
	const current = { screen: 0, generation: 0 };
	const queue: Queue = { frames: timeline(), pending: 0, animation: 0 };
	const show = playback(queue, { current, draw, decoded });
	function acknowledge() {
		// 復号器が取り出した分だけGo側に次の映像を要求する。
		const queued = queue.decoder?.decodeQueueSize ?? 0;

		while (queue.pending > queued) {
			queue.pending--;
			painted();
		}
	}

	function reset() {
		release(queue);
		acknowledge();
	}

	function decode({ screen, codec, value }: Packet) {
		if (
			screen !== current.screen ||
			codec !== "video/VP9" ||
			!current.generation
		) {
			return;
		}

		const bytes = Uint8Array.fromBase64(value);
		// Profile 0 で既存フレームの再表示を除き、同期コードまで確認する。
		const key =
			(bytes[0] & profileMask) === profileZero &&
			syncCode.every((byte, index) => bytes[index + 1] === byte);

		if (!queue.decoder && !key) {
			// 映像が画面情報より先に届くと、パケット欠落がなくても復号の基準を失う。
			refresh(screen);

			return;
		}

		const decoder =
			queue.decoder ?? start(queue, { show, failed, acknowledge });
		decoder.decode(
			chunk(bytes, { key, timestamp: queue.frames.receive(performance.now()) }),
		);
	}

	function receive(packet: Packet) {
		queue.pending++;
		decode(packet);
		acknowledge();
	}

	return { reset, header: headers(current, { reset, notify }), receive };
}
