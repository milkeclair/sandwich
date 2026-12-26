import { afterEach, expect, it } from "vitest";
import { createMetrics } from "./performance";
import { append } from "./samples/append";
import { clear } from "./samples/clear";
import { text } from "./samples/text";

const previousFrames = 100;
const currentFrames = 110;
const totalSeconds = 1.25;

const emitted =
	"jitterBufferEmittedCount" satisfies keyof RTCInboundRtpStreamStats;

function report({
	delay,
	frames,
	track = "screen",
}: {
	delay?: number;
	frames: number;
	track?: string;
}) {
	const stats = {
		id: "video",
		type: "inbound-rtp",
		trackIdentifier: track,
		jitterBufferDelay: delay,
		[emitted]: frames,
	};

	return { getStats: async () => new Map([[stats.id, stats]]) };
}

function start() {
	const metrics = createMetrics("VP9");
	metrics.source.track = "screen";

	return metrics;
}

afterEach(clear);

it("今回取り出した10枚の待機合計が0.25秒なら平均25msを表示する", async () => {
	const metrics = start();
	await metrics.read(report({ delay: 1, frames: previousFrames }));
	expect(
		await metrics.read(report({ delay: totalSeconds, frames: currentFrames })),
	).toContain("受信バッファ待ち 25.0 ms");
});

it("待機がゼロの区間も記録する", async () => {
	const metrics = start();
	await metrics.read(report({ delay: 1, frames: previousFrames }));
	await metrics.read(report({ delay: 1, frames: currentFrames }));
	append(metrics.sample ?? {});
	expect(JSON.parse(text())).toHaveProperty("bufferMs", 0);
});

it("待機時間を取得できない場合はログに値を含めない", async () => {
	const metrics = start();
	await metrics.read(report({ frames: previousFrames }));
	await metrics.read(report({ delay: 1, frames: currentFrames }));
	append(metrics.sample ?? {});
	expect(JSON.parse(text())).not.toHaveProperty("bufferMs");
});

it("取り出した映像がない区間は未取得にする", async () => {
	const metrics = start();
	await metrics.read(report({ delay: 1, frames: previousFrames }));
	await metrics.read(report({ delay: 1, frames: previousFrames }));
	expect(metrics.sample?.bufferMs).toBeUndefined();
});

it("累積待ち時間がリセットされた場合は差分を使わない", async () => {
	const metrics = start();
	await metrics.read(report({ delay: 1, frames: previousFrames }));
	await metrics.read(report({ delay: 0, frames: currentFrames }));
	expect(metrics.sample?.bufferMs).toBeUndefined();
});

it("モニターを切り替えた直後は前の映像の値を引かない", async () => {
	const metrics = start();
	await metrics.read(report({ delay: 1, frames: previousFrames }));
	metrics.source.track = "other";
	await metrics.read(
		report({ delay: totalSeconds, frames: currentFrames, track: "other" }),
	);
	expect(metrics.sample?.bufferMs).toBeUndefined();
});
