// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { position } from "./pointer/position.mjs";
import { bindInput } from "./session/input.js";

const size = 100;
beforeEach(() => {
	vi.useFakeTimers();
});
afterEach(() => {
	vi.useRealTimers();
});
describe("映像のスクロール", () => {
	function viewer() {
		const video = document.createElement("canvas");
		video.tabIndex = 0;
		video.width = video.height = size;
		video.getBoundingClientRect = () => new DOMRect(0, 0, size * 2, size);
		document.body.append(video);
		video.focus();
		const events: unknown[] = [];
		const send = (raw: string) => events.push(JSON.parse(raw));
		const channel = { readyState: "open", bufferedAmount: 0, send };
		const current = { enabled: true, role: "viewer", generation: 1, channel };
		bindInput({ current }, { video, finish: vi.fn() });

		return { video, events, current };
	}
	afterEach(() => document.body.replaceChildren());

	it("横方向だけの操作を上スクロールに変換しない", () => {
		const { video, events } = viewer();
		video.dispatchEvent(new WheelEvent("wheel", { clientX: 100, deltaX: 4 }));
		expect(events).toEqual([]);
	});
	it("映像の左右の余白からは送らない", () => {
		const { video, events } = viewer();
		video.dispatchEvent(new WheelEvent("wheel", { clientX: 20, deltaY: 1 }));
		expect(events).toEqual([]);
	});
	it("移動の描画待ち中でもホイールの位置で操作し、古い位置に戻さない", async () => {
		const { video, events } = viewer();
		video.dispatchEvent(new PointerEvent("pointermove", { clientX: 60 }));
		video.dispatchEvent(new WheelEvent("wheel", { clientX: 100, deltaY: 1 }));
		await Promise.resolve();
		vi.advanceTimersToNextFrame();
		expect(events).toEqual([
			{ kind: "move", generation: 1, x: 32768, y: 0 },
			{ kind: "wheel", generation: 1, y: -120 },
		]);
	});
	it("画面切替直後は同じ座標でも移動を先に送り、連続スクロール中は繰り返さない", () => {
		const { video, events, current } = viewer();
		const wheel = () =>
			video.dispatchEvent(new WheelEvent("wheel", { clientX: 50, deltaY: -1 }));
		wheel();
		current.generation++;
		events.length = 0;
		wheel();
		wheel();
		expect(events).toEqual([
			{ kind: "move", generation: 2, x: 0, y: 0 },
			{ kind: "wheel", generation: 2, y: 120 },
			{ kind: "wheel", generation: 2, y: 120 },
		]);
	});
});

function drag() {
	const video = document.createElement("canvas");
	video.tabIndex = 0;
	video.width = video.height = size;
	video.getBoundingClientRect = () => new DOMRect(0, 0, size, size);
	video.setPointerCapture = vi.fn();
	document.body.append(video);
	const send = vi.fn();
	const channel = { readyState: "open", bufferedAmount: 0, send };
	const current = { enabled: true, role: "viewer", generation: 1, channel };
	bindInput({ current }, { video, finish: vi.fn() });
	function pointer(type: string, { clientX, buttons }: PointerEventInit) {
		video.dispatchEvent(
			new PointerEvent(type, {
				clientX,
				buttons,
				pointerId: 1,
				pointerType: "touch",
			}),
		);
	}

	return { video, send, pointer };
}

it("ドラッグの解放位置を送り、保留した古い位置へ戻さない", async () => {
	const { video, send, pointer } = drag();
	try {
		pointer("pointerdown", { clientX: 0, buttons: 1 });
		pointer("pointermove", { clientX: 25, buttons: 1 });
		await Promise.resolve();
		send.mockClear();
		pointer("pointermove", { clientX: 50, buttons: 1 });
		pointer("pointerup", { clientX: 100, buttons: 0 });
		await Promise.resolve();
		vi.advanceTimersToNextFrame();
		expect(send.mock.calls.map(([value]) => JSON.parse(value))).toEqual([
			{ kind: "move", generation: 1, x: 65535, y: 0 },
			{
				kind: "button",
				generation: 1,
				x: 65535,
				y: 0,
				code: "left",
				down: false,
			},
		]);
	} finally {
		video.remove();
	}
});

describe("画面座標", () => {
	const video = {
		width: size,
		height: size,
		getBoundingClientRect: () => new DOMRect(0, 0, size, size * 2),
	};

	it("上下の余白を除いた右下を最大座標にする", () => {
		expect(position(video, { clientX: 100, clientY: 150 })).toEqual({
			x: 65535,
			y: 65535,
		});
	});

	it("映像の下端から1ピクセル外れた入力は送らない", () => {
		expect(position(video, { clientX: 100, clientY: 151 })).toBeUndefined();
	});

	it("表示領域がないときは座標を送らない", () => {
		const hidden = { ...video, getBoundingClientRect: () => new DOMRect() };
		expect(position(hidden, { clientX: 0, clientY: 0 })).toBeUndefined();
	});
});

it("別の指のキャンセル後も元の指でドラッグを終えられる", () => {
	const { video, send, pointer } = drag();
	try {
		pointer("pointerdown", { clientX: 0, buttons: 1 });
		video.dispatchEvent(
			new PointerEvent("pointerdown", {
				pointerType: "touch",
				pointerId: 2,
				buttons: 1,
				clientX: 50,
			}),
		);
		video.dispatchEvent(
			new PointerEvent("pointercancel", { pointerType: "touch", pointerId: 2 }),
		);
		pointer("pointerup", { clientX: 100, buttons: 0 });
		expect(JSON.parse(send.mock.calls.at(-1)?.[0])).toMatchObject({
			kind: "button",
			down: false,
			x: 65535,
		});
	} finally {
		video.remove();
	}
});

it("操作中の指がキャンセルされたら入力を一度だけ解除する", () => {
	const { video, send, pointer } = drag();
	try {
		pointer("pointerdown", { clientX: 0, buttons: 1 });
		send.mockClear();
		pointer("pointercancel", { buttons: 0 });
		pointer("lostpointercapture", { buttons: 0 });
		expect(send.mock.calls.map(([raw]) => JSON.parse(raw))).toEqual([
			{ kind: "reset", generation: 1 },
		]);
	} finally {
		video.remove();
	}
});
