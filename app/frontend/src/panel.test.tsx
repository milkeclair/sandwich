// @vitest-environment happy-dom

import { expect, it, vi } from "vitest";
import { open } from "./tests/panel";
import { wheelEvent } from "./tests/wheel";

const id = "11111111-2222-4333-8444-555555555555";

it("相手の照合が終わるまでは復旧画像を要求しない", () => {
	const {
		receive,
		events,
		host: { current },
	} = open(id);
	current.matched = false;
	receive({ id, kind: "start" });
	vi.advanceTimersToNextFrame();
	expect(events).toEqual([]);
});

it("最初の描画後に押したキーだけを順番通りに送る", async () => {
	const {
		receive,
		show,
		events,
		inputs: { key },
	} = open(id);
	receive({ id, kind: "start" });
	key("keydown");
	const nextGeneration = 3;
	await show(nextGeneration);
	key("keydown");
	key("keyup");
	expect(events).toEqual([
		{ id, seq: 1, kind: "next" },
		{ id, seq: 2, kind: "shown", generation: 3 },
		{ id, seq: 3, kind: "key", generation: 3, code: "KeyA", down: true },
		{ id, seq: 4, kind: "key", generation: 3, code: "KeyA", down: false },
	]);
});

it("復旧画面でもスクロール前に映像上の座標を送る", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id);
	receive({ id, kind: "start" });
	await show(2);
	video.dispatchEvent(wheelEvent({ clientX: 50, clientY: 50, deltaY: 1 }));
	expect(events.slice(-2)).toEqual([
		{ id, seq: 3, kind: "move", generation: 2, x: 32768, y: 32768 },
		{ id, seq: 4, kind: "wheel", generation: 2, y: -120 },
	]);
});

it("復旧画面の世代をまたいで長押しを送らない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { key },
	} = open(id);
	receive({ id, kind: "start" });
	await show(1);
	key("keydown");
	await show(2);
	events.length = 0;
	key("keydown", { repeat: true });
	key("keyup");
	expect(events).toEqual([]);
});

it("復号中に終了したら入力も画像も残さない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { key },
		host: { drawImage },
	} = open(id);
	receive({ id, kind: "start" });
	const drawing = show(1);
	receive({ id, kind: "end" });
	await drawing;
	key("keydown");
	expect(drawImage).not.toHaveBeenCalled();
	expect(events.at(-1)).toEqual({ id, seq: 2, kind: "stop" });
});

it("以前の接続で発生した終了通知が現在の接続を止めない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { key },
	} = open(id);
	receive({ id, kind: "start" });
	await show(1);
	receive({ id: "11111111-2222-4333-8444-555555555558", kind: "end" });
	key("keydown");
	expect(events.at(-1)).toMatchObject({ id, kind: "key", down: true });
});

it("画面の変更後に前の画面の移動予約を実行しない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id);
	receive({ id, kind: "start" });
	await show(1);
	vi.advanceTimersToNextFrame();
	receive({
		id,
		kind: "picture",
		picture: { generation: 2, image: "/9j/2Q==" },
	});
	video.dispatchEvent(
		new PointerEvent("pointermove", { clientX: 50, clientY: 50 }),
	);
	await Promise.resolve();
	vi.advanceTimersToNextFrame();
	expect(events).not.toContainEqual(expect.objectContaining({ kind: "move" }));
});

it("復旧画面の切り替え前に発生したスクロールが遅れて届いても送らない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id);
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	const pending = wheelEvent({
		clientX: 50,
		clientY: 50,
		deltaY: 1,
	});
	await show(2);
	events.length = 0;
	video.dispatchEvent(pending);
	expect(events).toEqual([]);
});

it("画面切り替え前のクリックで新しい画面のドラッグを開始しない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { video },
	} = open(id);
	video.setPointerCapture = vi.fn();
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	const pending = new PointerEvent("pointerdown", {
		pointerId: 1,
		button: 0,
		buttons: 1,
	});
	await show(2);
	events.length = 0;
	video.dispatchEvent(pending);
	expect(events).toEqual([]);
});

it("表示開始と同じ時刻に丸められた入力は新旧を区別できないので送らない", async () => {
	const {
		receive,
		show,
		events,
		inputs: { key },
	} = open(id);
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1, 0);
	events.length = 0;
	key("keydown");
	expect(events).toEqual([]);
});
