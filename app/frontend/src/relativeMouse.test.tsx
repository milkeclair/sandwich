// @vitest-environment happy-dom
import { fireEvent } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { movement } from "./session/movement";
import { query } from "./session/query";
import { setup } from "./tests/monitor";
import { resetMac } from "./tests/resetMac";
import { trustedClick } from "./tests/trustedClick";

afterEach(resetMac);

async function capture() {
	const { video, current, events } = setup({ postMessage: vi.fn() });
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	Object.assign(current, { relativeMouse: true });
	video.focus();
	await trustedClick(query("#lockMouse"));
	window.sandwichLock?.("locked");
	events.length = 0;

	return { video, current, events };
}

it("画面端でも同じ方向の移動量を送り続ける", async () => {
	const { current, events } = await capture();
	Object.assign(current, { position: { x: 65535, y: 0 } });
	const right = 40;
	const up = -12;
	window.sandwichMotion?.(right, up);
	window.sandwichMotion?.(right, up);
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "move", relative: true, generation: 2, x: right, y: up },
		{ kind: "move", relative: true, generation: 2, x: right, y: up },
	]);
});

it("小数を持ち越して負方向の細かい移動を失わない", async () => {
	const { events } = await capture();
	const half = -0.5;
	window.sandwichMotion?.(half, 0);
	window.sandwichMotion?.(half, 0);
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "move", relative: true, generation: 2, x: -1, y: 0 },
	]);
});

it("固定中のボタン押下と解放で絶対座標を送り直さない", async () => {
	const { video, events } = await capture();
	fireEvent.pointerDown(video, { button: 0, pointerId: 1 });
	fireEvent.pointerUp(video, { button: 0, pointerId: 1 });
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "button", code: "left", down: true, generation: 2, relative: true },
		{
			kind: "button",
			code: "left",
			down: false,
			generation: 2,
			relative: true,
		},
	]);
});

it("固定中のスクロールでは位置を送り直さない", async () => {
	const { video, events } = await capture();
	fireEvent.wheel(video, { deltaY: 120 });
	expect(events.map((raw) => JSON.parse(raw).kind)).toEqual(["wheel"]);
});

it("固定を解除したら通常座標へ戻す", async () => {
	const { video, current } = await capture();
	window.sandwichLock?.("released");
	const transmit = vi.fn();
	const move = movement({ current }, { video, transmit });
	move(new MouseEvent("pointermove", { clientX: 0, clientY: 0 }));
	expect(transmit).toHaveBeenCalledWith("move", { x: 0, y: 0 });
});

it("カーソル同期中にドラッグしても予測位置を移動量として送らない", async () => {
	const { video, current, events } = await capture();
	Object.assign(current, { cursorSync: true, position: { x: 65535, y: 0 } });
	fireEvent.pointerDown(video, { button: 0, pointerId: 1 });
	const right = 40;
	const up = -12;
	window.sandwichMotion?.(right, up);
	fireEvent.pointerUp(video, { button: 0, pointerId: 1 });
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "button", code: "left", down: true, generation: 2, relative: true },
		{ kind: "move", motion: 1, relative: true, generation: 2, x: 40, y: -12 },
		{
			kind: "button",
			code: "left",
			down: false,
			generation: 2,
			relative: true,
		},
	]);
});

it("マウス固定直後も高精度スクロールを失わない", async () => {
	const { current, video, events } = await capture();
	Object.assign(current, { fineWheel: true });
	fireEvent.wheel(video, { deltaY: 2 });
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "wheel", generation: 2, relative: true, y: -2, code: "pixel" },
	]);
});
