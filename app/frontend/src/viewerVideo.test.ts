// @vitest-environment jsdom
import { afterEach, expect, it, vi } from "vitest";
import { decoder } from "./tests/decoder";
import { video } from "./viewerVideo";

const frame = { screen: 0, codec: "video/VP9", value: "gkmDQgAn8BZwAA==" };
const period = 17;
const microseconds = 1000;
const count = 180;

function player() {
	vi.useFakeTimers();
	decoder();
	const draw = vi.fn();
	const tick = vi.fn<(callback: () => void) => number>(() => 1);
	vi.stubGlobal("requestAnimationFrame", tick);
	const stream = video({
		draw,
		notify: vi.fn(),
		failed: vi.fn(),
		painted: vi.fn(),
	});
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 0,
			count: 1,
			generation: 1,
			codec: "VP9",
		}),
	);

	return { stream, draw, tick };
}

afterEach(() => {
	vi.unstubAllGlobals();
	vi.useRealTimers();
});

it("描画を止めても復号が続けば、再開時に最新の映像を描画する", () => {
	const { stream, draw, tick } = player();

	Array.from({ length: count }).forEach(() => {
		stream.receive(frame);
		vi.advanceTimersByTime(period);
	});

	const paint = tick.mock.calls[0][0];
	paint();
	stream.reset();
	expect(draw.mock.calls[1][0].timestamp).toBe(
		(count - 1) * period * microseconds,
	);
});

it("描画待ちで置き換えた枚数も次の描画区間に含める", () => {
	const { stream, draw, tick } = player();
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	const paint = tick.mock.calls[0][0];
	paint();
	stream.reset();
	expect(draw.mock.calls[1][1].received).toBe(2);
});

it("画面の切り替えで前の描画待ち枚数を引き継がない", () => {
	const { stream, draw } = player();
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 1,
			count: 2,
			generation: 2,
			codec: "VP9",
		}),
	);
	stream.receive({ ...frame, screen: 1 });
	vi.advanceTimersByTime(period);
	stream.reset();
	expect(draw.mock.calls[1][1].received).toBe(1);
});
