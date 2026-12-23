const percent = 100;
const milliseconds = 1000;

interface Packets {
	received: number;
	lost: number;
	retransmitted: number;
}

export interface Inbound {
	id: string;
	track: string;
	frames: { received: number; dropped: number; decoded: number };
	seconds: number;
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

function changes(current: Inbound, previous: Inbound) {
	const received = delta(current.packets.received, previous.packets.received);
	const missing = delta(current.packets.lost, previous.packets.lost);
	const retransmitted = delta(
		current.packets.retransmitted,
		previous.packets.retransmitted,
	);
	const decoded = delta(current.frames.decoded, previous.frames.decoded);
	const seconds = current.seconds - previous.seconds;

	const packetLossPct =
		received !== undefined && missing !== undefined && received + missing > 0
			? (percent * missing) / (received + missing)
			: undefined;

	return {
		packets: { received, missing, retransmitted, packetLossPct },
		framesReceived: delta(current.frames.received, previous.frames.received),
		framesDropped: delta(current.frames.dropped, previous.frames.dropped),
		decoded,
		decodeMs:
			decoded && seconds >= 0 ? (seconds * milliseconds) / decoded : undefined,
	};
}

interface Reception {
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
			},
			seconds: video.totalDecodeTime,
			packets: {
				received: video.packetsReceived,
				lost: video.packetsLost,
				retransmitted: video.retransmittedPacketsReceived,
			},
		};
		result.current = current;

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
