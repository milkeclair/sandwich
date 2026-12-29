// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { query } from "./session/query";
import { viewer } from "./tests/display";
import { setup } from "./tests/monitor";

const dwellMs = 2_000;
const width = 320;
const height = 240;
const middle = 120;
const right = 319;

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

it("右端から16pxでは1,999msまで待ち、2秒で右隣を選ぶ", () => {
	const { move, events } = setup();
	move(middle);
	const edge = 16;
	move(width - edge);
	vi.advanceTimersByTime(dwellMs - 1);
	expect(events.map((raw) => JSON.parse(raw).kind)).not.toContain("select");
	vi.advanceTimersByTime(1);
	expect(JSON.parse(events.at(-1) ?? "null")).toMatchObject({
		kind: "select",
		screen: 0,
	});
});

it("ドラッグ中はモニターを変えない", () => {
	const { move, current } = setup();
	move(middle);
	move(right, 1);
	vi.advanceTimersByTime(dwellMs);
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
	Object.assign(connection.current, { landing: { screen: 1, side: "right" } });
	draw();
	expect(events).toEqual([
		"draw",
		'{"kind":"shown","screen":1,"generation":2}',
		'{"kind":"move","generation":2,"x":32768,"y":32768}',
	]);
});

it("右の上下2台の境界上なら下側のモニターを選ぶ", () => {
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
	vi.advanceTimersByTime(dwellMs);
	expect(current).toMatchObject({ landing: { screen: 2, side: "right" } });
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
	vi.advanceTimersByTime(dwellMs);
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
	vi.advanceTimersByTime(dwellMs);
	expect(current).toMatchObject({ landing: { screen: 0, side: "bottom" } });
});

it("外から映像の端に入っただけでは隣へ移らない", () => {
	const { current, move } = setup();
	move(right);
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("キーを押したまま端に移動しても切り替えない", () => {
	const { current, move } = setup();
	move(middle);
	Object.assign(current, { keys: new Set(["KeyA"]) });
	move(right);
	vi.advanceTimersByTime(dwellMs);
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
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("右端から17pxでは2秒待っても移動しない", () => {
	const { move, current } = setup();
	const outside = 17;
	move(middle);
	move(width - outside);
	vi.advanceTimersByTime(dwellMs);
	expect(current.screen).toBe(1);
});

it("タブで別のモニターを選んでも原寸固定を伝える", () => {
	const { events } = setup();
	query("#resolution").value = "0";
	fireEvent.click(screen.getByRole("tab", { name: "モニター 1" }));
	expect(JSON.parse(events.at(-1) ?? "null")).toMatchObject({
		kind: "select",
		screen: 0,
		limit: 0,
		fixed: true,
	});
});
