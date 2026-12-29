// @vitest-environment happy-dom

import { cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { showTabs } from "./monitor/showTabs";
import { bindControls } from "./session/controls";
import { bindInput } from "./session/input";
import { query } from "./session/query";
import { viewer } from "./tests/display";

afterEach(cleanup);
afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

const width = 320;
const height = 240;
const center = { clientX: width / 2, clientY: height / 2 };

function switchScreen() {
	vi.useFakeTimers();
	const { video, connection, events, draw } = viewer();
	video.getBoundingClientRect = () => new DOMRect(0, 0, width, height);

	if (video.parentElement) {
		video.parentElement.scrollTo = vi.fn();
	}

	const transmit = bindInput(connection, { video, finish: vi.fn() });
	bindControls(connection, {
		video,
		monitor: query("#monitor"),
		fps: query("#fps"),
		zoom: query("#zoom"),
		transmit,
		request: vi.fn(),
		finish: vi.fn(),
	});
	const session = connection.current;
	Object.assign(session, { generation: 1, screen: 0, enabled: true });
	const group = screen.getByRole("tablist", { hidden: true });
	showTabs(group, { screen: 0, count: 2 });
	const pending = new KeyboardEvent("keydown", { bubbles: true, code: "KeyA" });

	fireEvent.click(screen.getByRole("tab", { name: "モニター 2" }));

	return { video, events, draw, pending };
}

function selected() {
	const { video, events, draw, pending } = switchScreen();
	draw();
	vi.advanceTimersByTime(1);
	const tab = screen.getByRole("tab", { selected: true });
	tab.focus();
	events.length = 0;

	return { video, events, tab, pending };
}

it("選択済みのタブにフォーカスが戻っても最初の移動を送る", async () => {
	const { video, events } = selected();
	fireEvent.pointerMove(video, { ...center, pointerType: "mouse" });
	await Promise.resolve();
	expect(events.map((raw) => JSON.parse(raw).kind)).toEqual(["move"]);
});

it("選択済みのタブから映像をクリックせず最初のキーを送る", () => {
	const { tab, events } = selected();
	fireEvent.keyDown(tab, { code: "KeyA", key: "a" });
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "key", generation: 2, code: "KeyA", down: true },
	]);
});

it("選択済みタブから映像上でホイールを動かすとスクロールする", () => {
	const { video, events } = selected();
	fireEvent.wheel(video, { ...center, deltaY: 1 });
	expect(events.map((raw) => JSON.parse(raw).kind)).toEqual(["move", "wheel"]);
});

it("タブ間の移動キーをホストに送らない", () => {
	const { tab, events } = selected();
	fireEvent.keyDown(tab, { key: "ArrowLeft", code: "ArrowLeft" });
	expect(events).toEqual([]);
});

it("前画面のキーはタブに遅れて届いても送らない", () => {
	const { tab, pending, events } = selected();
	tab.dispatchEvent(pending);
	expect(events).toEqual([]);
});

it("選択していないタブからキーを送信しない", () => {
	const { events } = selected();
	const other = screen.getByRole("tab", { selected: false });
	other.focus();
	fireEvent.keyDown(other, { key: "a", code: "KeyA" });
	expect(events).toEqual([]);
});

it("映像を待っている間に入力を開始しない", () => {
	const { video, events } = switchScreen();
	events.length = 0;
	fireEvent.pointerMove(video, { ...center, pointerType: "mouse" });
	fireEvent.keyDown(document.body, { key: "a", code: "KeyA" });
	expect(events).toEqual([]);
});

it("矢印で選択済みタブへ戻ってキーを離してもタブの移動を続けられる", () => {
	const { tab } = selected();
	const other = screen.getByRole("tab", { selected: false });
	other.focus();
	fireEvent.keyDown(other, { key: "ArrowRight", code: "ArrowRight" });
	fireEvent.keyUp(tab, { key: "ArrowRight", code: "ArrowRight" });
	expect(document.activeElement).toBe(tab);
});

it("タブに届いた前画面のキーの解放だけで映像にフォーカスを移さない", () => {
	const { tab } = selected();
	fireEvent.keyUp(tab, { key: "a", code: "KeyA" });
	expect(document.activeElement).toBe(tab);
});

it("前の画面から続くキーリピートでタブからフォーカスを奪わない", () => {
	const { tab } = selected();
	fireEvent.keyDown(tab, { key: "a", code: "KeyA", repeat: true });
	expect(document.activeElement).toBe(tab);
});

it("別ウィンドウから戻った後も矢印キーでタブを選べる", () => {
	const { events } = selected();
	const other = screen.getByRole("tab", { selected: false });
	other.focus();
	fireEvent.blur(window);
	fireEvent.focus(window);
	events.length = 0;
	fireEvent.keyDown(document.activeElement ?? document.body, {
		key: "ArrowRight",
		code: "ArrowRight",
	});
	expect(document.activeElement).toBe(
		screen.getByRole("tab", { selected: true }),
	);
	expect(events).toEqual([]);
});

it("別ウィンドウから戻ってFPSを選ぶキーを相手に送らない", () => {
	const { events } = selected();
	const tools = document.querySelector<HTMLDetailsElement>("#tools");
	const rate = document.querySelector<HTMLElement>("#rate");

	if (!tools || !rate) {
		throw Error("操作メニューがありません");
	}

	tools.open = true;
	rate.hidden = false;
	screen.getByRole("combobox", { name: "フレームレート" }).focus();
	fireEvent.blur(window);
	fireEvent.focus(window);
	events.length = 0;
	fireEvent.keyDown(document.activeElement ?? document.body, {
		key: "ArrowDown",
		code: "ArrowDown",
	});
	expect(events).toEqual([]);
});

it("映像を操作中に別ウィンドウから戻ると最初のキーが届く", () => {
	const { video, events } = selected();
	video.focus();
	fireEvent.blur(window);
	fireEvent.focus(window);
	events.length = 0;
	fireEvent.keyDown(document.activeElement ?? document.body, {
		key: "a",
		code: "KeyA",
	});
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "key", generation: 2, code: "KeyA", down: true },
	]);
});

it("タブで移動したときは描画後も相手のカーソルを動かさない", () => {
	const { events, draw } = switchScreen();
	draw();
	expect(events.slice(-2)).toEqual([
		"draw",
		'{"kind":"shown","screen":1,"generation":2}',
	]);
});
