// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { relative } from "./pointer/relative";
import { setup } from "./tests/monitor";

afterEach(() => {
	Reflect.deleteProperty(document, "pointerLockElement");
});

it("固定中は端に2秒いてもモニターを移らない", () => {
	const { video, current, move } = setup();
	const middle = 120;
	const right = 319;
	const dwellMs = 2000;
	move(middle);
	move(right);
	Object.defineProperty(document, "pointerLockElement", {
		value: video,
		configurable: true,
	});
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("固定中は相対移動を現在の位置に加えて画面内に収める", () => {
	const { video } = setup();
	const event = new MouseEvent("pointermove");
	Object.defineProperties(event, {
		movementX: { value: 320 },
		movementY: { value: -240 },
	});
	expect(relative(video, { event, origin: undefined })).toEqual({
		x: 65535,
		y: 0,
	});
});

it("固定中のクリックでは固定を開始した位置に飛ばない", () => {
	const { video } = setup();
	const origin = { x: 10, y: 50 };
	const event = new MouseEvent("pointerdown", { clientX: 240 });
	expect(relative(video, { origin, event })).toEqual(origin);
});

it("Escで固定を解除し、相手へEscを送らない", () => {
	const { video, events } = setup();
	const release = vi.fn();
	Object.defineProperty(document, "pointerLockElement", {
		value: video,
		configurable: true,
	});
	Object.defineProperty(document, "exitPointerLock", {
		value: release,
		configurable: true,
	});
	try {
		document.dispatchEvent(
			new KeyboardEvent("keydown", {
				key: "Escape",
				code: "Escape",
				bubbles: true,
			}),
		);
		expect(release).toHaveBeenCalledOnce();
		expect(events).toEqual([]);
	} finally {
		Reflect.deleteProperty(document, "exitPointerLock");
	}
});
