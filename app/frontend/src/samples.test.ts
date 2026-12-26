import { afterEach, expect, it, vi } from "vitest";
import { append as addSample } from "./samples/append";
import { clear as clearSamples } from "./samples/clear";
import { text as samples } from "./samples/text";

const maxRows = 900;
const maxBytes = 1_048_576;
const expired = 900_001;

afterEach(() => {
	clearSamples();
	vi.restoreAllMocks();
});
it("900件を超えたら最も古い区間を除く", () => {
	for (const index of Array(maxRows + 1).keys()) {
		addSample({ drawn: index });
	}

	const lines = samples().split("\n");
	expect(lines).toHaveLength(maxRows);
	expect(JSON.parse(lines[0]).drawn).toBe(1);
});
it("中断後に記録を再開すると直近15分より前の区間を除く", () => {
	vi.spyOn(performance, "now")
		.mockReturnValueOnce(0)
		.mockReturnValueOnce(expired);
	addSample({ fps: 10 });
	addSample({ fps: 30 });
	expect(samples().split("\n")).toHaveLength(1);
});
it("許可した計測項目以外と欠測値は保存しない", () => {
	addSample({
		id: 123456,
		ip: 12,
		drawn: 0,
		rttMs: NaN,
		rxKbps: undefined,
	});
	expect(JSON.parse(samples())).toEqual({
		timeMs: expect.any(Number),
		drawn: 0,
	});
});
const sample = {
	hostIntervalUs: 1000000,
	hostFrames: 60,
	hostBuffered: 0,
	hostCoalesced: 0,
	hostBackpressure: 0,
	captureUsMean: 4100,
	captureUsP95: 8200,
	captureUsMax: 9200,
	convertUsMean: 1200,
	convertUsP95: 1800,
	convertUsMax: 2200,
	compressUsMean: 5000,
	compressUsP95: 7000,
	compressUsMax: 9000,
	writeUsMean: 400,
	writeUsP95: 800,
	writeUsMax: 1000,
	paceUsMean: 300,
	paceUsP95: 700,
	paceUsMax: 950,
	frameBytesMean: 20000,
	frameBytesP95: 90000,
	frameBytesMax: 200000,
	width: 3840,
	height: 2160,
	targetFps: 60,
	intervalMs: 1000.1,
	fps: 59.9999,
	drawn: 60,
	framesReceived: 60,
	framesDropped: 0,
	decoded: 60,
	drawLossPct: 0,
	decodeMs: 12,
	decodeMsP95: 15,
	decodeMsMax: 20,
	drawMs: 2.3,
	drawMsP95: 4.2,
	drawMsMax: 8.5,
	targetBps: 8000000,
	encodeMs: 5,
	rttMs: 10,
	rxKbps: 5000,
	txKbps: 100,
	jitterMs: 10,
	bufferMs: 18.123,
	received: 1000,
	missing: 5,
	retransmitted: 3,
	packetLossPct: 0.5,
};

it("最大件数を保存上限内で出力できる", () => {
	Array.from({ length: maxRows }).forEach(() => {
		addSample(sample);
	});

	expect(samples().split("\n")).toHaveLength(maxRows);
	expect(new TextEncoder().encode(samples()).length).toBeLessThan(maxBytes);
});
it("極端に長い数値が続いても保存上限を超えない", () => {
	const large = Object.fromEntries(
		Object.keys(sample).map((key) => [key, Number.MAX_VALUE]),
	);

	Array.from({ length: maxRows }).forEach(() => {
		addSample(large);
	});

	expect(samples().length).toBeLessThanOrEqual(maxBytes);
});

it("受信側で破棄がなかった区間と枚数を取得できない区間を区別する", () => {
	addSample({ framesReceived: 30, framesDropped: 0 });
	addSample({ framesReceived: 20 });
	const [first, second] = samples().split("\n");
	expect(JSON.parse(first)).toMatchObject({
		framesReceived: 30,
		framesDropped: 0,
	});
	expect(JSON.parse(second)).not.toHaveProperty("framesDropped");
});

it("復号と描画の時間だけを数値で保存し、経路の識別情報を含めない", () => {
	const timings = {
		decodeMs: 2,
		decodeMsP95: 3,
		decodeMsMax: 4,
		drawMs: 0,
		drawMsP95: 1,
		drawMsMax: 2,
	};
	addSample({ ...timings, trackIdentifier: 123, address: 456 });
	expect(JSON.parse(samples())).toEqual({
		timeMs: expect.any(Number),
		...timings,
	});
});
