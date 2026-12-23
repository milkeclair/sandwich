// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { cancelMove } from "./pointer/cancelMove.mjs";
import { queueMove } from "./pointer/queueMove.mjs";
import { released } from "./pointer/released.mjs";

beforeEach(() => {
	vi.useFakeTimers();
});
afterEach(() => {
	vi.useRealTimers();
});

describe("ポインターの移動", () => {
	it("最初の移動は描画を待たずに送る", async () => {
		const send = vi.fn();
		const move = new PointerEvent("pointermove");
		queueMove({ generation: 1 }, { event: move, send: send });
		await Promise.resolve();
		expect(send).toHaveBeenCalledExactlyOnceWith(move);
	});

	it("初動の後は描画ごとに最新の座標だけを送り、停止後に再送しない", async () => {
		const session = { generation: 1 };
		const send = vi.fn();
		const first = 10;
		const pending = 20;
		const second = 30;

		const next = 40;
		const third = 50;
		const move = (clientX: number) =>
			queueMove(session, {
				event: new PointerEvent("pointermove", { clientX }),
				send: send,
			});
		move(first);
		await Promise.resolve();
		move(pending);
		await Promise.resolve();
		move(second);
		vi.advanceTimersToNextFrame();
		move(next);
		await Promise.resolve();
		move(third);
		vi.advanceTimersToNextFrame();
		vi.advanceTimersToNextFrame();
		expect(send.mock.calls.map(([event]) => event.clientX)).toEqual([
			first,
			second,
			third,
		]);
	});

	it("初動後にキャンセルすると保留中の移動を破棄する", async () => {
		const session = { generation: 1 };
		const send = vi.fn();
		queueMove(session, { event: new PointerEvent("pointermove"), send: send });
		await Promise.resolve();
		queueMove(session, { event: new PointerEvent("pointermove"), send: send });
		cancelMove(session);
		vi.advanceTimersToNextFrame();
		expect(send).toHaveBeenCalledTimes(1);
	});
});

describe("保留中の移動", () => {
	it("モニター切り替え直後の最初の移動は新しい画面にだけ送る", async () => {
		const session = { generation: 1 };
		const previous = vi.fn();
		const current = vi.fn();
		queueMove(session, {
			event: new PointerEvent("pointermove"),
			send: previous,
		});
		cancelMove(session);
		session.generation++;
		const move = new PointerEvent("pointermove", { clientX: 80 });
		queueMove(session, { event: move, send: current });
		await Promise.resolve();
		vi.advanceTimersToNextFrame();
		expect(previous).not.toHaveBeenCalled();
		expect(current).toHaveBeenCalledExactlyOnceWith(move);
	});

	it("同じ処理内で続けて届いた最後の座標だけを送る", async () => {
		const session = { generation: 1 };
		const send = vi.fn();
		queueMove(session, {
			event: new PointerEvent("pointermove", { clientX: 10 }),
			send: send,
		});
		const latest = new PointerEvent("pointermove", { clientX: 90 });
		queueMove(session, { event: latest, send: send });
		await Promise.resolve();
		vi.advanceTimersToNextFrame();
		expect(send.mock.calls.map(([event]) => event.clientX)).toEqual([
			latest.clientX,
		]);
	});
	it("中断した移動を送らない", async () => {
		const session = { generation: 1 };
		const send = vi.fn();
		queueMove(session, { event: new PointerEvent("pointermove"), send: send });
		cancelMove(session);
		await Promise.resolve();
		vi.advanceTimersToNextFrame();
		expect(send).not.toHaveBeenCalled();
	});
	it("切り替え前のモニターの移動を破棄する", async () => {
		const session = { generation: 1 };
		const send = vi.fn();
		queueMove(session, { event: new PointerEvent("pointermove"), send: send });
		session.generation++;
		await Promise.resolve();
		vi.advanceTimersToNextFrame();
		expect(send).not.toHaveBeenCalled();
	});
});

describe("ドラッグの終了", () => {
	it("右ボタンが残っていても左ボタンの解放を検出する", () => {
		const drag = { id: 1, code: "left" };
		expect(released(drag, { pointerId: 1, buttons: 2 })).toBe(true);
	});
	it("左ボタンが残っていても右ボタンの解放を検出する", () => {
		const drag = { id: 1, code: "right" };
		expect(released(drag, { pointerId: 1, buttons: 1 })).toBe(true);
	});
	it("右ボタンを追加で押しても左ドラッグを継続する", () => {
		const drag = { id: 1, code: "left" };
		expect(released(drag, { pointerId: 1, buttons: 3 })).toBe(false);
	});
	it("別の指を離してもドラッグを継続する", () => {
		const drag = { id: 1, code: "left" };
		expect(released(drag, { pointerId: 2, buttons: 0 })).toBe(false);
	});
});
