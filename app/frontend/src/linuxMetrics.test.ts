// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import { createMetrics } from "./performance";
import { linuxMedia } from "./session/linuxMedia";
import { decoder } from "./tests/decoder";
import { video } from "./viewerVideo";

const half = 50;
const frame = { screen: 0, codec: "video/VP9", value: "gkmDQgAn8BZwAA==" };
const peer = { getStats: async () => new Map() };

function monitor() {
	vi.useFakeTimers();
	const delay = decoder();
	const tick = vi.fn<(callback: () => void) => number>(() => 1);
	vi.stubGlobal("requestAnimationFrame", tick);
	const metrics = createMetrics("VP9");
	const session = {
		screen: 0,
		generation: 1,
		header: { generation: 1, encode: -1 },
		metrics,
	};
	const canvas = { getContext: () => ({ drawImage: vi.fn() }) };
	const media = linuxMedia(
		{ current: session },
		{ session, video: canvas, activate: vi.fn() },
	);
	const stream = video({
		...media,
		notify: vi.fn(),
		painted: vi.fn(),
		failed: vi.fn(),
	});
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 0,
			generation: 1,
			count: 1,
			codec: "VP9",
		}),
	);

	return {
		metrics,
		receive() {
			stream.receive(frame);
			vi.advanceTimersByTime(delay);
		},
		paint() {
			tick.mock.calls[0][0]();
		},
		reset: stream.reset,
	};
}

afterEach(() => {
	vi.unstubAllGlobals();
	vi.useRealTimers();
});

it("描画が停止している間も復号した枚数をその区間に記録する", async () => {
	const view = monitor();
	view.receive();
	view.receive();
	await view.metrics.read(peer);
	view.reset();
	expect(view.metrics.sample?.decoded).toBe(2);
});

it("描画待ちの映像を置き換えた時点で描画落ちに含める", async () => {
	const view = monitor();
	view.receive();
	view.receive();
	view.receive();
	await view.metrics.read(peer);
	view.reset();
	expect(view.metrics.sample?.drawLossPct).toBe(half);
});

it("復帰時は前の区間で置き換えた映像を二重に数えない", async () => {
	const view = monitor();
	view.receive();
	view.receive();
	view.receive();
	await view.metrics.read(peer);
	view.paint();
	await view.metrics.read(peer);
	view.reset();
	expect(view.metrics.sample?.drawLossPct).toBe(0);
});

it("停止中に復号済みの映像を表示しても復帰後の復号枚数は増えない", async () => {
	const view = monitor();
	view.receive();
	view.receive();
	await view.metrics.read(peer);
	view.paint();
	await view.metrics.read(peer);
	view.reset();
	expect(view.metrics.sample?.decoded).toBe(0);
});
