// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { draw } from "./draw";

const video = {
	width: 10,
	height: 20,
	getContext: () => ({ drawImage: vi.fn() }),
};
const picture = {
	width: 10,
	height: 20,
	image: document.createElement("canvas"),
	options: undefined,
	timing: undefined,
};

afterEach(() => {
	vi.restoreAllMocks();
});

it("計測していない場合は描画の前後で時計を読まない", () => {
	const clock = vi.spyOn(performance, "now");
	draw(video, picture);
	expect(clock).not.toHaveBeenCalled();
});

it("描画が終わるまでの経過時間をミリ秒で記録する", () => {
	const timing = { add: vi.fn() };
	vi.spyOn(performance, "now").mockReturnValueOnce(1).mockReturnValueOnce(2);
	draw(video, { ...picture, timing });
	expect(timing.add).toHaveBeenCalledWith(1);
});
