// @vitest-environment happy-dom
import { fireEvent, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { painter } from "./session/paint";
import { showPreview } from "./session/showPreview";
import { setup } from "./tests/monitor";
import { track } from "./tests/track";

const target = 0;
const width = 640;
const height = 360;
function select() {
	const view = setup();
	fireEvent.click(screen.getByRole("tab", { name: "モニター 1" }));

	return view;
}

it("映像が来る前は元のスクロール位置を保つ", () => {
	const { video } = select();
	expect(video.parentElement?.scrollTo).not.toHaveBeenCalled();
});

it("切り替え中に旧モニターの映像が来ても入力を再開しない", () => {
	const { current, draw, events } = select();
	draw();
	expect(current).toMatchObject({ enabled: false });
	expect(events).not.toContain("draw");
});

function paintTarget() {
	const { current, video, events } = select();
	Object.assign(current.header, {
		screen: target,
		generation: current.generation,
	});
	const activate = vi.fn();
	const paint = painter(
		{ current },
		{
			session: current,
			video,
			index: target,
			track: track(target).track,
			activate,
		},
	);

	return { video, events, activate, paint };
}

it("映像要素にフレームがなければ元の表示を保つ", () => {
	const { video, paint, activate } = paintTarget();
	const before = [video.width, video.height];
	const player = document.createElement("video");
	Object.defineProperty(player, "readyState", { value: 0 });
	paint(player, { width, height });
	expect([video.width, video.height]).toEqual(before);
	expect(activate).not.toHaveBeenCalled();
});

it("先読み画像の描画失敗で元のキャンバスを消さない", () => {
	const { video, current } = setup();
	const before = [video.width, video.height];
	Object.assign(current, {
		preview: {
			id: 1,
			screen: target,
			generation: current.generation,
			started: performance.now(),
			bitmap: { width, height, close: vi.fn() },
		},
	});
	const fail = () => ({
		drawImage: () => {
			throw Error("描画失敗");
		},
	});
	Object.defineProperty(video, "getContext", {
		value: fail,
		configurable: true,
	});
	const buffer = document.createElement("canvas");
	Object.defineProperty(buffer, "getContext", { value: fail });
	vi.spyOn(document, "createElement").mockReturnValueOnce(buffer);
	showPreview(current, { screen: target, video });
	expect([video.width, video.height]).toEqual(before);
});

it("移動先の準備ができてから表示と入力先を切り替える", () => {
	const { paint, activate, events } = paintTarget();
	activate.mockImplementation(() => events.push("activate"));
	const frame = document.createElement("canvas");
	frame.width = width;
	frame.height = height;
	paint(frame, { width, height });
	expect(events.slice(-2)).toEqual(["draw", "activate"]);
});
