// @vitest-environment jsdom
import { cleanup, render } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "./App";
import { bindDesktop } from "./session/desktop";
import { bindInput } from "./session/input";

const side = 100;

const id = "11111111-2222-4333-8444-555555555555";

function open() {
	vi.useFakeTimers();
	const { container } = render(<App />);
	const video = container.querySelector("canvas");

	if (!video) {
		throw Error("操作画面がありません");
	}

	const drawImage = vi.fn();
	Object.defineProperty(video, "getContext", { value: () => ({ drawImage }) });
	video.getBoundingClientRect = () => new DOMRect(0, 0, side, side);
	Object.defineProperty(HTMLImageElement.prototype, "decode", {
		configurable: true,
		value: () => Promise.resolve(),
	});
	vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(
		side,
	);
	vi.spyOn(HTMLImageElement.prototype, "naturalHeight", "get").mockReturnValue(
		side,
	);
	const events: unknown[] = [];
	const bridge = {
		postMessage(raw: string) {
			events.push(JSON.parse(raw.slice("sandwich:desktop:".length)));
		},
	};
	const current: {
		role: string;
		nonce: string;
		device: { id: string };
		matched: boolean;
		peer?: { close: () => void };
	} = {
		role: "viewer",
		nonce: id,
		device: { id: "ABCD-EFGH-JKMN" },
		matched: true,
	};
	const state = { current };
	const finish = vi.fn(() => current.peer?.close());
	bindInput(state, { video, finish });
	const retry = vi.fn();
	const receive = bindDesktop(state, {
		video,
		bridge,
		finish,
		retry,
		tray: vi.fn(),
	});
	async function show(generation: number, elapsed = 1) {
		vi.advanceTimersToNextFrame();
		receive({
			id,
			kind: "picture",
			picture: { generation, image: "/9j/2Q==" },
		});
		await Promise.resolve();
		vi.advanceTimersByTime(elapsed);
	}

	const key = (type: string, { repeat = false } = {}) => {
		video.dispatchEvent(
			new KeyboardEvent(type, { code: "KeyA", bubbles: true, repeat }),
		);
	};

	return { receive, retry, current, show, events, key, video, drawImage };
}

afterEach(() => {
	cleanup();
	Reflect.deleteProperty(HTMLImageElement.prototype, "decode");
	vi.restoreAllMocks();
	vi.useRealTimers();
});

it("相手の照合が終わるまでは復旧画像を要求しない", () => {
	const { current, receive, events } = open();
	current.matched = false;
	receive({ id, kind: "start" });
	vi.advanceTimersToNextFrame();
	expect(events).toEqual([]);
});

it("最初の描画後に押したキーだけを順番通りに送る", async () => {
	const { receive, show, key, events } = open();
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
	const { video, receive, show, events } = open();
	receive({ id, kind: "start" });
	await show(2);
	video.dispatchEvent(
		new WheelEvent("wheel", { clientX: 50, clientY: 50, deltaY: 1 }),
	);
	expect(events.slice(-2)).toEqual([
		{ id, seq: 3, kind: "move", generation: 2, x: 32768, y: 32768 },
		{ id, seq: 4, kind: "wheel", generation: 2, y: -120 },
	]);
});

it("復旧画面の世代をまたいで長押しを送らない", async () => {
	const { receive, show, key, events } = open();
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
	const { receive, show, key, events, drawImage } = open();
	receive({ id, kind: "start" });
	const drawing = show(1);
	receive({ id, kind: "end" });
	await drawing;
	key("keydown");
	expect(drawImage).not.toHaveBeenCalled();
	expect(events.at(-1)).toEqual({ id, seq: 2, kind: "stop" });
});

it("以前の接続で発生した終了通知が現在の接続を止めない", async () => {
	const { receive, show, events, key } = open();
	receive({ id, kind: "start" });
	await show(1);
	receive({ id: "11111111-2222-4333-8444-555555555558", kind: "end" });
	key("keydown");
	expect(events.at(-1)).toMatchObject({ id, kind: "key", down: true });
});

it("画面の変更後に前の画面の移動予約を実行しない", async () => {
	const { video, receive, show, events } = open();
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

it("表示後のWayVNCから通常共有への移行を要求する", async () => {
	const { receive, show, retry, current } = open();
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	receive({ id, kind: "end", reason: "handoff" });
	expect(retry).toHaveBeenCalledWith(current);
});

it("本人確認に失敗したときは再接続しない", () => {
	const { receive, retry } = open();
	receive({ id, kind: "start", protocol: "vnc" });
	receive({ id, kind: "end", reason: "login" });
	expect(retry).not.toHaveBeenCalled();
});

it("手動で閉じた後に届いた終了通知から再接続しない", async () => {
	const { receive, show, retry, current } = open();
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	current.peer?.close();
	receive({ id, kind: "end", reason: "handoff" });
	expect(retry).not.toHaveBeenCalled();
});

it("復旧画面の切り替え前に発生したスクロールが遅れて届いても送らない", async () => {
	const { video, receive, show, events } = open();
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1);
	const pending = new WheelEvent("wheel", {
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
	const { video, receive, show, events } = open();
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
	const { receive, show, key, events } = open();
	receive({ id, kind: "start", protocol: "vnc" });
	await show(1, 0);
	events.length = 0;
	key("keydown");
	expect(events).toEqual([]);
});
