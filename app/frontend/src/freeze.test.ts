// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { testChannel } from "./tests/channel";

const { incoming, resetChannel } = testChannel;
const pulseMs = 900;
const request = JSON.stringify({ kind: "refresh", screen: 0, generation: 1 });

afterEach(resetChannel);

function stalled(source = {}) {
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	vi.spyOn(document, "visibilityState", "get").mockReturnValue("visible");

	return incoming({
		viewer: {
			active: true,
			metrics: { source },
			enabled: true,
			lastDrawn: 0,
			players: new Map([[0, {}]]),
			header: { screen: 0, generation: 1, codec: "AV1" },
		},
	});
}

it("映像情報が途切れても操作経路から復旧を要求する", async () => {
	const { wire } = stalled();
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(wire.send).toHaveBeenCalledWith(request);
});

it("映像情報が途切れても復旧要求を連打しない", async () => {
	const { wire } = stalled();
	const beforeRetry = 1599;
	await vi.advanceTimersByTimeAsync(beforeRetry);
	expect(
		wire.send.mock.calls.filter(([text]) => text === request),
	).toHaveLength(1);
});

it("非表示中は映像の再送を求めない", async () => {
	const { wire } = stalled();
	vi.spyOn(document, "visibilityState", "get").mockReturnValue("hidden");
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(wire.send).not.toHaveBeenCalledWith(request);
});

it("旧接続のタイマーが新しい接続に影響しない", async () => {
	const { wire, finish } = stalled();
	finish();
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(wire.send).not.toHaveBeenCalledWith(request);
});

it("操作経路での復旧要求を再送パケットとは別に計上する", async () => {
	const source = { refreshes: 0 };
	stalled(source);
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(source.refreshes).toBe(1);
});

it("次の映像情報を待つ間に描画が戻れば再送を求めない", async () => {
	const { current, wire } = stalled();
	await vi.advanceTimersByTimeAsync(pulseMs / 2);
	Object.assign(current, { lastDrawn: performance.now() });
	await vi.advanceTimersByTimeAsync(pulseMs / 2);
	expect(wire.send).not.toHaveBeenCalledWith(request);
});

it("モニターを移動した直後は以前のトラックを復旧しない", async () => {
	const { current, wire } = stalled();
	Object.assign(current, { generation: 2 });
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(wire.send).not.toHaveBeenCalledWith(request);
});

it("別のウィンドウを操作中でも表示中の映像は復旧する", async () => {
	const { wire } = stalled();
	vi.spyOn(document, "hasFocus").mockReturnValue(false);
	await vi.advanceTimersByTimeAsync(pulseMs);
	expect(wire.send).toHaveBeenCalledWith(request);
});

it("生存通知直前の描画停止を次の生存通知まで待たない", async () => {
	const { current, wire } = stalled();
	await vi.advanceTimersByTimeAsync(pulseMs / 2);
	Object.assign(current, { lastDrawn: performance.now() });
	const untilCheck = 650;
	await vi.advanceTimersByTimeAsync(untilCheck);
	expect(wire.send).toHaveBeenCalledWith(request);
});

it("映像の判定頻度を上げても生存通知を増やさない", async () => {
	const { wire } = stalled();
	await vi.advanceTimersByTimeAsync(pulseMs * 2);
	expect(
		wire.send.mock.calls.filter(([text]) => text === '{"kind":"alive"}'),
	).toHaveLength(2);
});
