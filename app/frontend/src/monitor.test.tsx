// @vitest-environment jsdom
import { cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { bindControls } from "./session/controls";
import { bindInput } from "./session/input";
import { viewer } from "./tests/display";

afterEach(() => {
	cleanup();
	vi.useRealTimers();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

const width = 320;
const height = 240;
const middle = 120;
const right = 319;

function setup() {
	vi.useFakeTimers();
	const { connection, video, draw, events } = viewer();
	const transmit = bindInput(connection, { video, finish: vi.fn() });
	const monitor = document.querySelector("#monitor");
	bindControls(connection, {
		video,
		monitor,
		fps: document.querySelector("#fps"),
		zoom: document.querySelector("#zoom"),
		transmit,
		request: vi.fn(),
		finish: vi.fn(),
	});
	video.getBoundingClientRect = () => new DOMRect(0, 0, width, height);

	if (video.parentElement) {
		video.parentElement.scrollTo = vi.fn();
	}

	const current = connection.current;
	Object.assign(current, {
		count: 2,
		edges: [
			{ screen: 0, side: "right", span: height, offset: 0, length: height },
		],
	});
	draw();
	vi.advanceTimersByTime(1);
	events.length = 0;
	function move(clientX: number, buttons = 0) {
		fireEvent.pointerMove(video, {
			pointerType: "mouse",
			clientX,
			clientY: middle,
			buttons,
		});
	}

	return { current, move, video, events, draw };
}

it("表示中のモニターを選択済みタブとして示す", () => {
	setup();
	expect(screen.getByRole("tab", { selected: true }).textContent).toBe("2");
});

it("タブを選ぶと古い入力を解放し、切り替え完了まで再選択できない", () => {
	const { events } = setup();
	const tab = screen.getByRole("tab", { name: "モニター 1" });
	fireEvent.click(tab);
	fireEvent.click(tab);
	expect(events.map((raw) => JSON.parse(raw))).toEqual([
		{ kind: "reset", generation: 2 },
		{ kind: "select", generation: 2, screen: 0, limit: 0 },
	]);
});

it("映像の内側から右端に移動すると右隣を選ぶ", () => {
	const { move, events } = setup();
	move(middle);
	move(right);
	expect(JSON.parse(events.at(-1) ?? "null")).toMatchObject({
		kind: "select",
		screen: 0,
	});
});

it("ドラッグ中はモニターを変えない", () => {
	const { move, current } = setup();
	move(middle);
	move(right, 1);
	expect(current.screen).toBe(1);
});

it("画面が一枚の場合はタブを表示しない", () => {
	const { draw, connection } = viewer();
	connection.current.header.count = 1;
	draw();
	expect(screen.queryByRole("tablist")).toBeNull();
});

it("新しいモニターが描画されてから移動先にカーソルを置く", () => {
	const { connection, draw, events } = viewer();
	Object.assign(connection.current, { landing: { screen: 1, x: 0, y: 1 } });
	draw();
	expect(events).toEqual([
		"draw",
		'{"kind":"shown","screen":1,"generation":2}',
		'{"kind":"move","generation":2,"x":0,"y":65535}',
	]);
});

it("右の上下2台の境界上なら下側の左上に移る", () => {
	const { video, current, move } = setup();
	Object.assign(current, {
		count: 3,
		edges: [
			{ screen: 0, side: "right", span: height, offset: 0, length: middle },
			{
				screen: 2,
				side: "right",
				span: height,
				offset: middle,
				length: middle,
			},
		],
	});
	move(middle);
	fireEvent.pointerMove(video, {
		pointerType: "mouse",
		clientX: right,
		clientY: middle,
	});
	expect(current).toMatchObject({ landing: { screen: 2, x: 0, y: 0 } });
});

it("画面の高さが重ならない部分は端に行っても切り替えない", () => {
	const { current, move } = setup();
	Object.assign(current, {
		edges: [
			{ screen: 0, side: "right", span: height, offset: 0, length: middle },
		],
	});
	move(middle);
	move(right);
	expect(current.screen).toBe(1);
});

it("映像の余白を除いた下端から下の画面へ移る", () => {
	const { video, current, move } = setup();
	Object.assign(current, {
		edges: [
			{ screen: 0, side: "bottom", span: width, offset: middle, length: width },
		],
	});
	video.getBoundingClientRect = () => new DOMRect(0, 0, width, width);
	move(middle);
	fireEvent.pointerMove(video, {
		pointerType: "mouse",
		clientX: middle,
		clientY: (width + height) / 2,
	});
	expect(current).toMatchObject({ landing: { screen: 0, x: 0, y: 0 } });
});

it("外から映像の端に入っただけでは隣へ移らない", () => {
	const { current, move } = setup();
	move(right);
	expect(current.screen).toBe(1);
});

it("キーを押したまま端に移動しても切り替えない", () => {
	const { current, move } = setup();
	move(middle);
	Object.assign(current, { keys: new Set(["KeyA"]) });
	move(right);
	expect(current.screen).toBe(1);
});

it("タッチで端までスワイプしても切り替えない", () => {
	const { current, video, move } = setup();
	move(middle);
	fireEvent.pointerMove(video, {
		pointerType: "touch",
		clientX: right,
		clientY: middle,
	});
	expect(current.screen).toBe(1);
});
