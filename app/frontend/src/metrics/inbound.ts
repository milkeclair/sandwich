const percent = 100;
const milliseconds = 1000;

interface Packets {
	received: number;
	lost: number;
	retransmitted: number;
	recovery: Recovery;
	bytes: number;
}

interface Recovery {
	nack: number;
	pli: number;
	fir: number;
	keys: number;
	freezes: number;
}

export interface Inbound {
	id: string;
	track: string;
	frames: {
		received: number;
		dropped: number;
		decoded: number;
		seconds: number;
	};
	buffer: { delay: number; emitted: number };
	packets: Packets;
}

interface Interval {
	previous?: Inbound;
	track?: string;
}

function delta(current: number, previous: number) {
	if (
		!Number.isSafeInteger(current) ||
		!Number.isSafeInteger(previous) ||
		current < previous
	) {
		return;
	}

	return current - previous;
}

// 累積時間は取り出したフレームだけ増える。受信枚数には待機中の映像も含まれる。
function bufferTime(current: Inbound["buffer"], previous: Inbound["buffer"]) {
	const frames = delta(current.emitted, previous.emitted);
	const seconds = current.delay - previous.delay;

	if (!frames || !Number.isFinite(seconds) || seconds < 0) {
		return;
	}

	return (seconds * milliseconds) / frames;
}

function recovery(current: Recovery, previous: Recovery) {
	return {
		nackCount: delta(current.nack, previous.nack),
		pliCount: delta(current.pli, previous.pli),
		firCount: delta(current.fir, previous.fir),
		keyFramesDecoded: delta(current.keys, previous.keys),
		freezeCount: delta(current.freezes, previous.freezes),
	};
}

function changes(current: Inbound, previous: Inbound) {
	const received = delta(current.packets.received, previous.packets.received);
	const missing = delta(current.packets.lost, previous.packets.lost);
	const retransmitted = delta(
		current.packets.retransmitted,
		previous.packets.retransmitted,
	);
	const decoded = delta(current.frames.decoded, previous.frames.decoded);
	const seconds = current.frames.seconds - previous.frames.seconds;

	const packetLossPct =
		received !== undefined && missing !== undefined && received + missing > 0
			? (percent * missing) / (received + missing)
			: undefined;

	return {
		recovery: recovery(current.packets.recovery, previous.packets.recovery),
		packets: {
			received,
			missing,
			retransmitted,
			packetLossPct,
			videoBytes: delta(current.packets.bytes, previous.packets.bytes),
		},
		timing: {
			bufferMs: bufferTime(current.buffer, previous.buffer),
			decodeMs:
				decoded && seconds >= 0
					? (seconds * milliseconds) / decoded
					: undefined,
		},
		frames: {
			framesReceived: delta(current.frames.received, previous.frames.received),
			framesDropped: delta(current.frames.dropped, previous.frames.dropped),
			decoded,
		},
	};
}

interface Reception {
	efficient?: number;
	current?: Inbound;
	interval?: ReturnType<typeof changes>;
	jitterMs?: number;
	lost?: number;
}

export function inbound(
	reports: RTCStatsReport,
	{ previous, track }: Interval,
) {
	if (!track) {
		return;
	}

	const result: Reception = {};

	for (const video of reports.values()) {
		if (video.type !== "inbound-rtp" || video.trackIdentifier !== track) {
			continue;
		}

		const current: Inbound = {
			id: video.id,
			track,
			frames: {
				received: video.framesReceived,
				dropped: video.framesDropped,
				decoded: video.framesDecoded,
				seconds: video.totalDecodeTime,
			},
			buffer: {
				delay: video.jitterBufferDelay,
				emitted: video.jitterBufferEmittedCount,
			},
			packets: {
				received: video.packetsReceived,
				lost: video.packetsLost,
				retransmitted: video.retransmittedPacketsReceived,
				recovery: {
					nack: video.nackCount,
					pli: video.pliCount,
					fir: video.firCount,
					keys: video.keyFramesDecoded,
					freezes: video.freezeCount,
				},
				bytes: video.bytesReceived,
			},
		};
		result.current = current;

		if (typeof video.powerEfficientDecoder === "boolean") {
			result.efficient = Number(video.powerEfficientDecoder);
		}

		if (previous && previous.id === current.id && previous.track === track) {
			result.interval = changes(current, previous);
		}

		if (Number.isFinite(video.jitter)) {
			result.jitterMs = video.jitter * milliseconds;
		}

		if (Number.isFinite(current.packets.lost)) {
			result.lost = current.packets.lost;
		}
	}

	return result;
}
