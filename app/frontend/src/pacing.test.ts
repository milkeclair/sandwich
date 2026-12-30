import { afterEach, expect, it } from "vitest";
import { summary } from "./metrics/summary";
import { createMetrics } from "./performance";
import { append } from "./samples/append";
import { clear } from "./samples/clear";
import { text } from "./samples/text";

const peer = { getStats: async () => new Map() };
const report = {
	hostFrames: 42,
	hostBuffered: 3,
	hostCoalesced: 2,
	hostBackpressure: 1,
	writeUsMean: 17500,
	paceUsMean: 16000,
	paceUsP95: 18300,
	paceUsMax: 28000,
};

afterEach(clear);

it("送出待ちを送出時間の内訳として表示する", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = report;
	expect(await metrics.read(peer)).toContain(
		"送出 17.5 ms（うち待機 16.0 ms）",
	);
});

it("以前のホストが通知しない待ち時間をゼロと表示しない", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = { hostFrames: 30, writeUsMean: 500 };
	expect(await metrics.read(peer)).not.toContain("うち待機");
});

it("待ち時間と取得見送りの内訳をマイクロ秒と件数のまま保存する", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = report;
	await metrics.read(peer);
	append(metrics.sample ?? {});
	expect(JSON.parse(text())).toMatchObject(report);
});

it("新しい報告がなければ前の区間の待機を記録しない", async () => {
	const metrics = createMetrics("VP9");
	metrics.source.host = report;
	await metrics.read(peer);
	await metrics.read(peer);
	expect(metrics.sample?.paceUsMax).toBeUndefined();
});

it("先行取得と送信側のエンコーダーをログに含める", async () => {
	const metrics = createMetrics("AV1");
	metrics.source.host = { hostFrames: 30, hostOverlaps: 4, av1Encoder: 1 };
	await metrics.read(peer);
	append(metrics.sample ?? {});
	expect(JSON.parse(text())).toMatchObject({ hostOverlaps: 4, av1Encoder: 1 });
});

it("Androidのハードウェア圧縮を区別する", () => {
	const label = summary({ hostFrames: 30, av1Encoder: 2 }, { codec: "AV1" });
	expect(label).toContain("AV1 (MediaCodec)");
});
