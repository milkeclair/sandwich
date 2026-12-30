// @vitest-environment happy-dom

import { afterEach, expect, it, vi } from "vitest";
import { bindInput } from "./session/input";
import { wheelEvent } from "./tests/wheel";

const step = 120;
const line = 40;
const half = step / 2;
const fraction = 0.5;
const pause = 250;

function viewer(hasFineWheel = true, platform = "darwin") {
	vi.useFakeTimers();
	const video = document.createElement("canvas");
	video.tabIndex = 0;
	video.width = video.height = step;
	video.getBoundingClientRect = () => new DOMRect(0, 0, step, step);
	document.body.append(video);
	video.focus();
	const deltas: number[] = [];
	function send(raw: string) {
		const msg = JSON.parse(raw);

		if (msg.kind === "wheel") {
			deltas.push(msg.y);
		}
	}
	const channel = { readyState: "open", bufferedAmount: 0, send };
	const current = {
		enabled: true,
		role: "viewer",
		generation: 1,
		channel,
		fineWheel: hasFineWheel,
	};
	const transmit = bindInput({ current }, { video, finish: vi.fn(), platform });
	function wheel(deltaY: number, deltaMode = 0) {
		video.dispatchEvent(
			wheelEvent({
				clientX: half,
				clientY: half,
				deltaY,
				deltaMode,
			}),
		);
	}

	return { wheel, deltas, current, transmit };
}
afterEach(() => {
	document.body.replaceChildren();
	vi.useRealTimers();
});

it("Macから小さな移動を1目盛りに増幅せず送る", () => {
	const { wheel, deltas } = viewer();
	wheel(1);
	expect(deltas).toEqual([-1]);
});

it("小数の移動を合算して1単位ずつ送る", () => {
	const { wheel, deltas } = viewer();
	wheel(fraction);
	wheel(fraction);
	expect(deltas).toEqual([-1]);
});

it("慣性が弱まると送信量も減らす", () => {
	const { wheel, deltas } = viewer();
	wheel(half);
	wheel(2);
	wheel(1);
	expect(deltas).toEqual([-half, -2, -1]);
});

it("行単位の通知は3行で1目盛りに換算する", () => {
	const { wheel, deltas } = viewer();
	wheel(-1, WheelEvent.DOM_DELTA_LINE);
	expect(deltas).toEqual([line]);
});

it("大きな通知でも1回に送る量を制限する", () => {
	const { wheel, deltas } = viewer();
	wheel(-step * 2);
	expect(deltas).toEqual([step]);
});

it("旧版には1目盛り分をまとめて送る", () => {
	const { wheel, deltas } = viewer(false);
	wheel(half);
	wheel(half);
	expect(deltas).toEqual([-step]);
});

it("逆に動かしたときは前の方向の端数を使わない", () => {
	const { wheel, deltas } = viewer(false);
	wheel(half);
	wheel(-half);
	expect(deltas).toEqual([]);
});

it("モニターの変更前の端数は使わない", () => {
	const { wheel, deltas, current } = viewer(false);
	wheel(half);
	current.generation++;
	wheel(half);
	expect(deltas).toEqual([]);
});

it("フォーカスを外す前の端数は使わない", () => {
	const { wheel, deltas, transmit } = viewer(false);
	wheel(half);
	transmit("reset");
	wheel(half);
	expect(deltas).toEqual([]);
});

it("時間を置いた別の操作には端数を持ち越さない", () => {
	const { wheel, deltas } = viewer(false);
	wheel(half);
	vi.advanceTimersByTime(pause);
	wheel(half);
	expect(deltas).toEqual([]);
});

it("Windowsの小さな移動量を維持する", () => {
	const { wheel, deltas } = viewer(undefined, "windows");
	wheel(2);
	expect(deltas).toEqual([-2]);
});

it("Waylandからの小数スクロールを合算する", () => {
	const { wheel, deltas } = viewer(undefined, "linux");
	wheel(fraction);
	wheel(fraction);
	expect(deltas).toEqual([-1]);
});
