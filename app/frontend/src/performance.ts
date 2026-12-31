import { hostSample } from "./hostSample";
import { type Inbound, inbound } from "./metrics/inbound";
import { type Route, route } from "./metrics/route";
import { summary } from "./metrics/summary";
import { timings } from "./metrics/timings";

const milliseconds = 1000;
const percent = 100;

interface Counters {
	frames: number;
	received: number;
	decode: ReturnType<typeof timings>;
	draw: ReturnType<typeof timings>;
	encode?: number;
}

interface History {
	presented?: number;
	start: number;
	transport?: Route;
	video?: Inbound;
}

interface Source {
	moves?: Record<string, number>;
	refreshes?: number;
	isWebCodecs?: boolean;
	host?: unknown;
	track?: string;
}

interface Metrics {
	source: Source;
	counters: Counters;
	sample?: Record<string, number | undefined>;
	present(count: number): void;
	read(peer: Pick<RTCPeerConnection, "getStats">): Promise<string>;
}

function counters(): Counters {
	return { frames: 0, received: 0, decode: timings(), draw: timings() };
}

function reset(metrics: Metrics, history: History) {
	const now = performance.now();
	const snapshot = {
		timing: { now, interval: now - history.start },
		source: {
			track: metrics.source.track,
			refreshes: metrics.source.refreshes ?? 0,
			isWebCodecs: metrics.source.isWebCodecs,
			host: Object.assign(
				hostSample(metrics.source.host),
				metrics.source.moves,
			),
		},
		last: history.transport,
		previous: history.video,
		counts: metrics.counters,
	};

	// 取得失敗を挟んで前の区間との差分を取らないよう、非同期処理の前に切り替える。
	history.start = now;
	history.transport = undefined;
	history.video = undefined;
	metrics.source.host = undefined;
	metrics.source.refreshes = 0;
	metrics.sample = undefined;
	metrics.counters = counters();

	return snapshot;
}

function measure(snapshot: ReturnType<typeof reset>, reports: RTCStatsReport) {
	const { source, last, previous, counts, timing } = snapshot;
	const { now, interval } = timing;
	const { frames: drawn, received } = counts;
	const { track, host } = source;
	const transport = route(reports, { now, last });

	const video = inbound(reports, { previous, track });
	const decode = counts.decode.report();
	const draw = counts.draw.report();
	const decoded = source.isWebCodecs
		? (decode?.count ?? 0)
		: video?.interval?.frames.decoded;
	const packets = video?.interval?.packets;

	const expected = received || video?.interval?.frames.decoded;
	// 直接描画では動画要素からフレーム単位の復号時間を取得できない。
	const sample = {
		...host,
		...video?.interval?.recovery,
		refreshes: source.refreshes,
		intervalMs: interval,
		fps: interval > 0 ? (drawn * milliseconds) / interval : undefined,
		drawn,
		efficientDecoder: video?.efficient,
		framesReceived: video?.interval?.frames.framesReceived,
		framesDropped: video?.interval?.frames.framesDropped,
		decoded,
		drawLossPct: expected
			? Math.max(0, percent * (1 - drawn / expected))
			: undefined,
		decodeMs: decode?.mean ?? video?.interval?.timing.decodeMs,
		decodeMsP95: decode?.p95,
		decodeMsMax: decode?.max,
		drawMs: draw?.mean,
		drawMsP95: draw?.p95,
		drawMsMax: draw?.max,
		encodeMs: counts.encode,
		rttMs: transport?.rttMs,
		rxKbps: transport?.rxKbps,
		txKbps: transport?.txKbps,
		jitterMs: video?.jitterMs,
		bufferMs: video?.interval?.timing.bufferMs,
		videoBytes: packets?.videoBytes,
		received: packets?.received,
		missing: packets?.missing,
		retransmitted: packets?.retransmitted,
		packetLossPct: packets?.packetLossPct,
	};

	return { sample, video, transport };
}

export function createMetrics(codec: string): Metrics {
	const history: History = { start: performance.now() };

	return {
		source: { moves: { moveSeen: 0, moveSent: 0, moveWindow: 0 } },
		counters: counters(),
		present(count) {
			this.counters.received +=
				history.presented === undefined
					? 1
					: Math.max(1, count - history.presented);
			history.presented = count;
		},
		async read(peer) {
			const snapshot = reset(this, history);
			const { sample, video, transport } = measure(
				snapshot,
				await peer.getStats(),
			);
			history.transport = transport?.current;
			history.video = video?.current;
			this.sample = sample;

			return summary(sample, { codec, lost: video?.lost });
		},
	};
}
