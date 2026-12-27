// @vitest-environment happy-dom

import { cleanup, fireEvent, render } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { App } from "../App";
import { bindInput } from "../session/input";
import { query } from "../session/query";
import { bindViewport } from "../session/viewport";
import type { Session } from "../sessionState";
import { layout } from "../tests/touchLayout";

const width = 360;
const height = 800;
const middle = 400;
const center = 180;
const top = 40;

const start = 100;
const end = 280;
const second = 2;
const maximum = 65535;

afterEach(cleanup);
afterEach(() => {
	vi.unstubAllGlobals();
});

function setup() {
	vi.stubGlobal("sandwichAndroid", { postMessage: vi.fn() });
	render(<App />);
	const video = query("canvas");
	const parent = video.parentElement;
	const mode = document.querySelector<HTMLSelectElement>("#touchMode");

	if (!parent || !mode) {
		throw Error();
	}

	const events: string[] = [];
	const current: Session = {
		role: "viewer",
		enabled: true,
		generation: 1,
		channel: {
			readyState: "open",
			bufferedAmount: 0,
			send: (raw: string) => {
				events.push(raw);
			},
		},
	};
	const connection = { current };
	layout(video, { width, height });
	const finish = vi.fn();
	const transmit = bindInput(connection, { video, finish });
	const zoom = query("#zoom");
	bindViewport(connection, { video, zoom, transmit, finish });

	return { video, mode, current, events, zoom };
}

function finger(clientX: number, options: { id?: number; y?: number } = {}) {
	return {
		pointerType: "touch",
		pointerId: options.id ?? 1,
		clientX,
		clientY: options.y ?? top,
		button: 0,
	};
}

it("映像上の余白からスワイプしても移動だけを送る", () => {
	const { events, video } = setup();
	fireEvent.pointerDown(video, finger(start));
	fireEvent.pointerMove(video, finger(center));
	fireEvent.pointerUp(video, finger(center));
	expect(events.map((raw) => JSON.parse(raw).kind)).toEqual(["move"]);
});

it("指を置き直しても前のカーソル位置から続ける", () => {
	const { video, current } = setup();
	fireEvent.pointerDown(video, finger(start));
	fireEvent.pointerUp(video, finger(center));
	const initial = current.position?.x;
	fireEvent.pointerDown(video, finger(start));
	fireEvent.pointerUp(video, finger(center));
	expect(current.position?.x).toBeGreaterThan(initial ?? maximum);
});

it("画面端を越えてもカーソルを映像内に収める", () => {
	const { video, current } = setup();
	fireEvent.pointerDown(video, finger(0));
	fireEvent.pointerUp(video, finger(width));
	expect(current.position?.x).toBe(maximum);
});

it("トラックパッドではタップ位置に飛ばずカーソルをクリックする", () => {
	const { video, current, events } = setup();
	current.position = { x: 100, y: 200 };
	fireEvent.pointerDown(video, finger(end));
	fireEvent.pointerUp(video, finger(end));
	expect(
		events
			.map((raw) => JSON.parse(raw))
			.filter((item) => item.kind === "button"),
	).toMatchObject([
		{ x: 100, y: 200, down: true },
		{ x: 100, y: 200, down: false },
	]);
});

it("直接タッチは映像の余白をクリックしない", () => {
	const { video, mode, events } = setup();
	fireEvent.change(mode, { target: { value: "direct" } });
	fireEvent.pointerDown(video, finger(center));
	fireEvent.pointerUp(video, finger(center));
	expect(events).toHaveLength(0);
});

it("直接タッチでは映像内をタップした位置を送る", () => {
	const { video, mode, events } = setup();
	fireEvent.change(mode, { target: { value: "direct" } });
	fireEvent.pointerDown(video, finger(center, { y: middle }));
	fireEvent.pointerUp(video, finger(center, { y: middle }));
	expect(JSON.parse(events[0])).toMatchObject({
		kind: "move",
		x: 32768,
		y: 32768,
	});
});

it("2本指で拡大しても相手に入力を送らない", () => {
	const { video, events, zoom } = setup();
	fireEvent.pointerDown(video, finger(start));
	fireEvent.pointerDown(video, finger(center, { id: second }));
	fireEvent.pointerMove(video, finger(end, { id: second }));
	fireEvent.pointerUp(video, finger(end, { id: second }));
	fireEvent.pointerUp(video, finger(start));
	expect([zoom.selectedOptions[0].text, events]).toEqual(["225%", []]);
});

it("回転前から押していた指を離してもクリックしない", () => {
	const { video, events } = setup();
	fireEvent.pointerDown(video, finger(start));
	window.dispatchEvent(new Event("resize"));
	fireEvent.pointerUp(video, finger(start));
	expect(events).toHaveLength(0);
});

it("モニター変更前の入力を新しい画面に送らない", () => {
	const { video, current, events } = setup();
	fireEvent.pointerDown(video, finger(start));
	current.generation = second;
	fireEvent.pointerUp(video, finger(start));
	expect(events).toHaveLength(0);
});

it("回転後もピンチ倍率を維持し、メニューで全体表示に戻せる", () => {
	const { video, zoom } = setup();
	fireEvent.pointerDown(video, finger(start));
	fireEvent.pointerDown(video, finger(center, { id: second }));
	fireEvent.pointerMove(video, finger(end, { id: second }));
	vi.spyOn(
		video.closest("div") ?? video,
		"getBoundingClientRect",
	).mockReturnValue(new DOMRect(0, 0, height, width));
	window.dispatchEvent(new Event("resize"));
	expect(video.style.transform).toContain("scale(2.25)");
	fireEvent.change(zoom, { target: { value: "100" } });
	expect(video.style.transform).toContain("scale(1)");
});

it("直接タッチは2倍表示の左端を元画像の4分の1に合わせる", () => {
	const { video, mode, zoom, events } = setup();
	fireEvent.change(mode, { target: { value: "direct" } });
	fireEvent.change(zoom, { target: { value: "200" } });
	video.getBoundingClientRect = () =>
		new DOMRect(-center, -middle, width * second, height * second);
	fireEvent.pointerDown(video, finger(0, { y: middle }));
	fireEvent.pointerUp(video, finger(0, { y: middle }));
	expect(JSON.parse(events.at(-1) ?? "")).toMatchObject({
		kind: "button",
		x: 16384,
		y: 32768,
		down: false,
	});
});

it("拡大で隠れたカーソルは最初のタップで表示し、クリックしない", () => {
	const { video, current, zoom, events } = setup();
	current.position = { x: 0, y: 0 };
	fireEvent.change(zoom, { target: { value: "200" } });
	events.length = 0;
	fireEvent.pointerDown(video, finger(start));
	fireEvent.pointerUp(video, finger(start));
	expect(events).toHaveLength(0);
});
