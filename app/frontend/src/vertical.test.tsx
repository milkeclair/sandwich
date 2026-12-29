// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { arrive } from "./monitor/arrive";
import { bindEdges } from "./monitor/bindEdges";

const width = 480;
const height = 320;
const dwellMs = 2_000;

const inset = 12;
const edge = 16;
const maximum = 65535;

afterEach(() => {
	vi.restoreAllMocks();
	vi.useRealTimers();
	document.body.replaceChildren();
});

function canvas() {
	const video = document.createElement("canvas");
	video.width = width;
	video.height = height;
	video.tabIndex = 0;
	document.body.append(video);
	video.focus();
	video.getBoundingClientRect = () => new DOMRect(0, 0, width, height);

	return video;
}

function crossing(side: "top" | "bottom", { isTrusted = true } = {}) {
	vi.useFakeTimers();
	const video = canvas();
	const listeners = vi.spyOn(video, "addEventListener");
	const send = vi.fn();
	const current = {
		role: "viewer",
		enabled: true,
		screen: 0,
		generation: 1,
		count: 2,
		channel: { send, readyState: "open", bufferedAmount: 0 },
		edges: [{ side, screen: 1, span: width, offset: 0, length: width }],
	};
	const bridge = { postMessage: vi.fn() };
	function choose(screen: number) {
		current.enabled = false;
		current.generation++;
		current.screen = screen;
	}
	bindEdges({ current }, { video, choose, macCursor: bridge });
	const move = listeners.mock.calls.find(
		([kind]) => kind === "pointermove",
	)?.[1];

	if (typeof move !== "function") {
		throw Error("移動イベントを登録できません。");
	}

	const mouse = {
		clientX: width / 2,
		pointerType: "mouse",
		buttons: 0,
		isTrusted,
		timeStamp: performance.now(),
	};
	Reflect.apply(move, video, [{ ...mouse, clientY: height / 2 }]);
	Reflect.apply(move, video, [
		{ ...mouse, clientY: side === "top" ? edge : height - edge },
	]);

	return { current, video, bridge, send };
}

it("上への移動で先読みを表示したら手元の矢印を下へ送る", () => {
	const { bridge, send, current } = crossing("top");
	Object.assign(current, { preloads: { previewMs: 0 } });
	vi.advanceTimersByTime(dwellMs - 1);
	expect(bridge.postMessage).not.toHaveBeenCalled();
	vi.advanceTimersByTime(1);
	expect(bridge.postMessage).toHaveBeenCalledWith(
		`sandwich:cursor:${JSON.stringify({ x: ((width / 2 / (width - 1)) * width) / window.innerWidth, y: (height - inset) / window.innerHeight })}`,
	);
	expect(send).not.toHaveBeenCalled();
});

it("先読みがなければ下の映像が届いてから矢印を移動する", () => {
	const { bridge, send, current, video } = crossing("bottom");
	vi.advanceTimersByTime(dwellMs);
	expect(bridge.postMessage).not.toHaveBeenCalled();
	arrive(current, { video, bridge });
	expect(bridge.postMessage).toHaveBeenCalledOnce();
	expect(JSON.parse(send.mock.calls[0]?.[0]).y).toBe(
		Math.round((inset / height) * maximum),
	);
});

it("確定前にフォーカスを失えば矢印を動かさない", () => {
	const { bridge, video } = crossing("bottom");
	video.blur();
	vi.advanceTimersByTime(dwellMs);
	expect(bridge.postMessage).not.toHaveBeenCalled();
});

it("下に移動すると映像の上端から12px内側に手元の矢印を置く", () => {
	const { bridge, current, video } = crossing("bottom");
	vi.advanceTimersByTime(dwellMs);
	arrive(current, { video, bridge });
	const point = JSON.parse(
		bridge.postMessage.mock.calls[0]?.[0].slice("sandwich:cursor:".length),
	);
	expect(point.y).toBe(inset / window.innerHeight);
});

it("切り替え先の縦横比が変わった場合は映像の余白を補正する", () => {
	const { bridge, current, video } = crossing("bottom");
	vi.advanceTimersByTime(dwellMs);
	video.height = height / 2;
	arrive(current, { video, bridge });
	const point = JSON.parse(
		bridge.postMessage.mock.calls.at(-1)?.[0].slice("sandwich:cursor:".length),
	);
	const margin = (height - video.height) / 2;
	expect(point.y).toBe((margin + inset) / window.innerHeight);
});

it("合成イベントでは手元の矢印を移動しない", () => {
	const { bridge, current, video } = crossing("top", { isTrusted: false });
	vi.advanceTimersByTime(dwellMs);
	arrive(current, { video, bridge });
	expect(bridge.postMessage).not.toHaveBeenCalled();
});
