const bits = 8;
const milliseconds = 1000;

export interface Route {
	id: string;
	time: number;
	rx: number;
	tx: number;
}

function bitrate({ bytes, previous, elapsed }: Transfer) {
	if (
		!Number.isFinite(bytes) ||
		!Number.isFinite(previous) ||
		bytes < previous
	) {
		return;
	}

	return ((bytes - previous) * bits) / elapsed;
}

interface Transfer {
	bytes: number;
	previous: number;
	elapsed: number;
}

function activePair(reports: RTCStatsReport) {
	const route: { selected?: string } = {};

	for (const entry of reports.values()) {
		if (entry.type === "transport" && entry.selectedCandidatePairId) {
			route.selected = entry.selectedCandidatePairId;
		}
	}

	// 経路変更後も以前の候補にnominatedが残り得る。Pionからは選択済みの候補だけが届く。
	for (const entry of reports.values()) {
		if (entry.type !== "candidate-pair" || entry.state !== "succeeded") {
			continue;
		}

		if (route.selected ? entry.id === route.selected : entry.nominated) {
			return entry;
		}
	}
}

interface Interval {
	now: number;
	last?: Route;
}

export function route(reports: RTCStatsReport, { now, last }: Interval) {
	const pair = activePair(reports);

	if (!pair) {
		return;
	}

	const current: Route = {
		id: pair.id,
		time: now,
		rx: pair.bytesReceived,
		tx: pair.bytesSent,
	};
	const rttMs = Number.isFinite(pair.currentRoundTripTime)
		? pair.currentRoundTripTime * milliseconds
		: undefined;

	if (!last || last.id !== current.id || now <= last.time) {
		return { current, rttMs };
	}

	const elapsed = now - last.time;

	return {
		current,
		rttMs,
		rxKbps: bitrate({ bytes: current.rx, previous: last.rx, elapsed }),
		txKbps: bitrate({ bytes: current.tx, previous: last.tx, elapsed }),
	};
}
