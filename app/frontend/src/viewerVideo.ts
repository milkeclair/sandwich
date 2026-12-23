import { timeline } from "./frames.mjs";
import { headers } from "./viewerHeader";
import type { Media } from "./viewerTypes";

const microseconds = 1000;
const profileMask = 0xfc;
const profileZero = 0x80;
const syncCode = "\x49\x83\x42";
const payload = "data" satisfies keyof EncodedVideoChunkInit;

type Picture = { frame: VideoFrame; elapsed: number; received: number };
type Queue = {
	decoder?: VideoDecoder;
	pending: number;
	frames: ReturnType<typeof timeline>;
	latest?: Picture;
	animation: number;
};
type Output = {
	draw: Media["draw"];
	notify: (raw: string) => void;
	painted: () => void;
	failed: () => void;
};
type Packet = { screen: number; codec: string; value: string };

function chunk(
	raw: string,
	{ key, timestamp }: { key: boolean; timestamp: number },
) {
	return new EncodedVideoChunk({
		type: key ? "key" : "delta",
		timestamp,
		[payload]: Uint8Array.from(raw, (byte) => byte.charCodeAt(0)),
	});
}

function playback(
	queue: Queue,
	{
		current,
		draw,
	}: { current: { screen: number; generation: number }; draw: Media["draw"] },
) {
	function paint() {
		queue.animation = 0;

		if (!queue.latest) {
			return;
		}

		const { frame, elapsed, received } = queue.latest;
		queue.latest = undefined;
		queue.animation = requestAnimationFrame(paint);
		try {
			draw(frame, { ...current, elapsed, received });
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

		queue.latest?.frame.close();
		queue.latest = {
			frame,
			received: (queue.latest?.received ?? 0) + received,
			elapsed: Math.max(0, performance.now() - frame.timestamp / microseconds),
		};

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
	queue.latest?.frame.close();
	queue.latest = undefined;
	const { decoder } = queue;
	queue.decoder = undefined;

	if (decoder && decoder.state !== "closed") {
		decoder.close();
	}

	queue.frames = timeline();
}

export function video({ draw, notify, painted, failed }: Output) {
	const current = { screen: 0, generation: 0 };
	const queue: Queue = { frames: timeline(), pending: 0, animation: 0 };
	const show = playback(queue, { current, draw });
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

		const raw = atob(value);
		// Profile 0 で既存フレームの再表示を除き、同期コードまで確認する。
		const key =
			(raw.charCodeAt(0) & profileMask) === profileZero &&
			raw.startsWith(syncCode, 1);

		if (!queue.decoder && !key) {
			return;
		}

		const decoder =
			queue.decoder ?? start(queue, { show, failed, acknowledge });
		decoder.decode(
			chunk(raw, { key, timestamp: queue.frames.receive(performance.now()) }),
		);
	}

	function receive(packet: Packet) {
		queue.pending++;
		decode(packet);
		acknowledge();
	}

	return { reset, header: headers(current, { reset, notify }), receive };
}
