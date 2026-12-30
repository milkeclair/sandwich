// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { query } from "./session/query";
import { readDisplay } from "./session/readDisplay";
import { setup } from "./tests/monitor";
import { resetMac } from "./tests/resetMac";
import { trustedClick } from "./tests/trustedClick";

afterEach(resetMac);

function tools() {
	const postMessage = vi.fn();
	const { current, video } = setup({ postMessage });
	function refresh() {
		video.dispatchEvent(new Event("inputchange"));
	}

	return { current, refresh, postMessage, button: query("#lockMouse") };
}

it("対応通知がない端末では固定を表示せず直接の操作も受け付けない", async () => {
	const { button, postMessage } = tools();
	await trustedClick(button);
	expect(button.hidden).toBe(true);
	expect(postMessage).not.toHaveBeenCalled();
});

it("相対入力を通知した相手にだけ固定を表示する", () => {
	const { current, button, refresh } = tools();
	readDisplay(current, { ...current.header, relativeMouse: true });
	refresh();
	expect(button.hidden).toBe(false);
	readDisplay(current, current.header);
	refresh();
	expect(button.hidden).toBe(true);
});

it("操作元に固定APIがない場合は非表示にする", () => {
	const { current, video } = setup();
	Object.defineProperty(video, "requestPointerLock", { value: undefined });
	readDisplay(current, { ...current.header, relativeMouse: true });
	video.dispatchEvent(new Event("inputchange"));
	expect(query("#lockMouse").hidden).toBe(true);
});

it("確認画面では通常共有専用の設定を閉じる", () => {
	const { current, refresh } = tools();
	Object.assign(current, { consent: true, relativeMouse: true });
	query("#rate").hidden = query("#quality").hidden = false;
	refresh();
	expect(
		["#imeOn", "#imeOff", "#quality", "#rate", "#lockMouse"].filter(
			(id) => !query(id).hidden,
		),
	).toEqual([]);
});

it("切断後は次の接続へ固定ボタンを持ち越さない", () => {
	const { current, button, refresh } = tools();
	readDisplay(current, { ...current.header, relativeMouse: true });
	refresh();
	query("#stage").dispatchEvent(new Event("sessionend"));
	expect(button.hidden).toBe(true);
});

it("ネイティブ機能を接続していない画面に全画面と更新のボタンを出さない", () => {
	setup();
	expect(query("#full").hidden).toBe(true);
	expect(query("#updates").hidden).toBe(true);
});

it("復旧画面では通常のIME操作とマウス固定を表示しない", () => {
	const { current, refresh } = tools();
	Object.assign(current, { desktop: {}, relativeMouse: true });
	refresh();
	expect(
		["#imeOn", "#imeOff", "#lockMouse"].filter((id) => !query(id).hidden),
	).toEqual([]);
});

it("タッチ対応PCで操作方式を選べる", () => {
	const contacts = 5;
	vi.spyOn(navigator, "maxTouchPoints", "get").mockReturnValue(contacts);
	setup();
	expect(query("#touchControl").hidden).toBe(false);
});

it("キーボード非対応のホストにはIMEを表示しない", () => {
	const { current, refresh } = tools();
	readDisplay(current, { ...current.header, touchOnly: true });
	refresh();
	expect(query("#imeOn").hidden).toBe(true);
});

it("映像にカーソルを含む場合は別の矢印を重ねない", () => {
	const { current } = tools();
	readDisplay(current, {
		...current.header,
		cursorSync: true,
		embeddedCursor: true,
	});
	expect(current).toMatchObject({ cursorSync: false, embeddedCursor: true });
});
