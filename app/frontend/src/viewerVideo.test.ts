// @vitest-environment happy-dom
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
	const decoded = vi.fn();
	const tick = vi.fn<(callback: () => void) => number>(() => 1);
	vi.stubGlobal("requestAnimationFrame", tick);
	const refresh = vi.fn();
	const stream = video(
		{
			decoded,
			draw,
			notify: vi.fn(),
			failed: vi.fn(),
			painted: vi.fn(),
		},
		refresh,
	);
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 0,
			count: 1,
			generation: 1,
			codec: "VP9",
		}),
	);

	return { stream, draw, tick, decoded, refresh };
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

it("次の描画前に復号が進むと置き換えが通知される", () => {
	const { stream, decoded, tick } = player();
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	stream.receive(frame);
	vi.advanceTimersByTime(period);
	const paint = tick.mock.calls[0][0];
	paint();
	stream.reset();
	expect(decoded.mock.lastCall?.[0].replaced).toBe(true);
});

it("画面の切り替えで前の描画待ち枚数を引き継がない", () => {
	const { stream, decoded } = player();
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
	expect(decoded.mock.lastCall?.[0].replaced).toBe(false);
});

it("同期コードが途中で切れた映像から復号を始めない", () => {
	const { stream, decoded } = player();
	stream.receive({ ...frame, value: btoa("\x82\x49\x83") });
	vi.advanceTimersByTime(period);
	stream.reset();
	expect(decoded).not.toHaveBeenCalled();
});

it("キーフレームの末尾まで元のバイト列を復号器へ渡す", () => {
	const { stream } = player();
	const received = vi.fn();
	const payload = "data" satisfies keyof EncodedVideoChunkInit;
	vi.stubGlobal(
		"EncodedVideoChunk",
		function chunk(options: EncodedVideoChunkInit) {
			received(options);

			return { timestamp: options.timestamp };
		},
	);
	const raw = "\x82\x49\x83\x42\x00\xff\x80\x00";
	stream.receive({ ...frame, value: btoa(raw) });
	stream.reset();
	expect(received).toHaveBeenCalledWith(
		expect.objectContaining({
			type: "key",
			[payload]: Uint8Array.from(raw, (byte) => byte.charCodeAt(0)),
		}),
	);
});

it("画面情報より先にキーフレームが届いたら切り替え先の画像を再要求する", () => {
	const { stream, refresh } = player();
	stream.receive({ ...frame, screen: 1 });
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 1,
			generation: 2,
			count: 2,
			codec: "VP9",
		}),
	);
	stream.receive({ ...frame, screen: 1, value: btoa("\x86\x01") });
	expect(refresh).toHaveBeenCalledExactlyOnceWith(1);
	stream.reset();
});

it("未選択モニターの差分画像では再要求しない", () => {
	const { stream, refresh } = player();
	stream.receive({ ...frame, screen: 1, value: btoa("\x86\x01") });
	expect(refresh).not.toHaveBeenCalled();
	stream.reset();
});

it("復号が始まった後の差分画像では再要求しない", () => {
	const { stream, refresh } = player();
	stream.receive(frame);
	stream.receive({ ...frame, value: btoa("\x86\x01") });
	expect(refresh).not.toHaveBeenCalled();
	stream.reset();
});

it("AV1ではシーケンスヘッダーを含む映像から開始する", () => {
	const { stream, draw } = player();
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 0,
			count: 1,
			generation: 2,
			codec: "AV1",
		}),
	);
	stream.receive({ screen: 0, codec: "video/AV1", value: "CgIAATIBAQ==" });
	vi.advanceTimersByTime(period);
	expect(draw).toHaveBeenCalledOnce();
	stream.reset();
});

it("AV1で先に差分が届いた場合は再送を要求する", () => {
	const { stream, refresh } = player();
	stream.header(
		JSON.stringify({
			video: 1,
			screen: 0,
			count: 1,
			generation: 2,
			codec: "AV1",
		}),
	);
	stream.receive({ screen: 0, codec: "video/AV1", value: "MgEB" });
	expect(refresh).toHaveBeenCalledWith(0);
	stream.reset();
});
