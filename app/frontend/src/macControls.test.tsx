// @vitest-environment happy-dom
import { fireEvent } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { locked } from "./pointer/locked";
import { query } from "./session/query";
import { setup } from "./tests/monitor";
import { resetMac } from "./tests/resetMac";
import { trustedClick } from "./tests/trustedClick";

afterEach(resetMac);

function desktop() {
	const postMessage = vi.fn();
	const view = setup({ postMessage });
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	view.video.focus();

	const { current, events, video, move } = view;

	return { current, events, video, move, postMessage };
}

async function capture() {
	const view = desktop();
	Object.assign(view.current, { relativeMouse: true });
	await trustedClick(query("#lockMouse"));
	window.sandwichLock?.("locked");

	return view;
}

it("MacではWebViewの固定機能がなくてもアプリに依頼する", async () => {
	const { postMessage, video } = await capture();
	expect(postMessage).toHaveBeenCalledWith("sandwich:lock");
	expect(locked(video)).toBe(true);
});

it("固定後の相対移動を操作先へ届ける", async () => {
	const { events } = await capture();
	const delta = 32;
	window.sandwichMotion?.(delta, 0);
	expect(JSON.parse(events.at(-1) ?? "null")).toMatchObject({
		kind: "move",
		relative: true,
		x: delta,
		y: 0,
	});
});

it("Macの固定中に端に2秒間いても移動しない", async () => {
	const { move, current } = await capture();
	const edge = 319;
	const dwell = 2000;
	move(edge);
	vi.advanceTimersByTime(dwell);
	expect(current.screen).toBe(1);
});

it("Escを押すと固定を解除し、相手にEscを送らない", async () => {
	const { video, postMessage, events } = await capture();
	fireEvent.keyDown(video, { key: "Escape", code: "Escape" });
	expect(postMessage).toHaveBeenLastCalledWith("sandwich:unlock");
	expect(events.map((raw) => JSON.parse(raw).kind)).not.toContain("key");
});

it("固定完了前にフォーカスを失うと遅れた成功通知を採用しない", async () => {
	const { video, postMessage, current } = desktop();
	Object.assign(current, { relativeMouse: true });
	await trustedClick(query("#lockMouse"));
	fireEvent.blur(window);
	window.sandwichLock?.("locked");
	expect(locked(video)).toBe(false);
	expect(postMessage).toHaveBeenLastCalledWith("sandwich:unlock");
});

it("切断時にマウスを解放する", async () => {
	const { postMessage } = await capture();
	query("#stage").dispatchEvent(new Event("sessionend"));
	expect(postMessage).toHaveBeenLastCalledWith("sandwich:unlock");
});

it("かなキーと入力ソース通知が重なってもIMEを一度だけオンにする", () => {
	const { events, video } = desktop();
	window.sandwichIme?.("IMEOn");
	fireEvent.keyDown(video, { code: "Lang1" });
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual(["IMEOn", "IMEOn"]);
});

it("ABCを選んだら操作先のIMEをオフにする", () => {
	const { events } = desktop();
	window.sandwichIme?.("IMEOff");
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual([
		"IMEOff",
		"IMEOff",
	]);
});

it("映像から離れた状態では入力ソース変更を送らない", () => {
	const { events, video } = desktop();
	video.blur();
	window.sandwichIme?.("IMEOn");
	expect(events.map((raw) => JSON.parse(raw).kind)).not.toContain("key");
});

it("入力メニューでフォーカスを失った間の最終モードを復帰時に送る", () => {
	const { events } = desktop();
	vi.spyOn(document, "hasFocus").mockReturnValue(false);
	window.sandwichIme?.("IMEOn");
	window.sandwichIme?.("IMEOff");
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	fireEvent.focus(window);
	expect(events.map((raw) => JSON.parse(raw).code)).toEqual([
		"IMEOff",
		"IMEOff",
	]);
});

it("フォーカス復帰前にモニターが変わったらIMEを持ち越さない", () => {
	const { events, current } = desktop();
	vi.spyOn(document, "hasFocus").mockReturnValue(false);
	window.sandwichIme?.("IMEOn");
	current.generation += 1;
	vi.spyOn(document, "hasFocus").mockReturnValue(true);
	fireEvent.focus(window);
	expect(events).toEqual([]);
});
