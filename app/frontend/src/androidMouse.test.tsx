// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { query } from "./session/query";
import { setup } from "./tests/monitor";
import { resetMac } from "./tests/resetMac";
import { trustedClick } from "./tests/trustedClick";

afterEach(() => {
	resetMac();
	delete window.sandwichButton;
	delete window.sandwichMouse;
	delete window.sandwichWheel;
});

function android() {
	const postMessage = vi.fn();
	vi.stubGlobal("sandwichAndroid", { postMessage });
	const { video, current, events } = setup();
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	Object.assign(current, { relativeMouse: true, fineWheel: true });
	video.focus();

	return { events, postMessage, button: query("#lockMouse") };
}

it("Androidでマウスが接続されたときだけ固定を表示する", () => {
	const { button } = android();
	window.sandwichMouse?.(true);
	expect(button.hidden).toBe(false);
	window.sandwichMouse?.(false);
	expect(button.hidden).toBe(true);
});

it("Androidの固定中だけボタン操作を送りマウスを外すと解除する", async () => {
	const { button, events, postMessage } = android();
	window.sandwichMouse?.(true);
	await trustedClick(button);
	window.sandwichLock?.("locked");
	events.length = 0;

	const isDown = true;
	window.sandwichButton?.("right", isDown);
	window.sandwichMouse?.(false);
	window.sandwichButton?.("left", isDown);
	expect(events.map((raw) => JSON.parse(raw).kind)).toEqual([
		"button",
		"reset",
	]);
	expect(postMessage).toHaveBeenCalledWith("sandwich:unlock");
});

it("Androidで固定中のホイールを画面移動なしで送る", async () => {
	const { button, events } = android();
	window.sandwichMouse?.(true);
	await trustedClick(button);
	window.sandwichLock?.("locked");
	events.length = 0;

	window.sandwichWheel?.(1);
	expect(events.map((raw) => JSON.parse(raw).kind)).toEqual(["wheel"]);
});
