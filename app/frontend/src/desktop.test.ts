// @vitest-environment happy-dom
import { afterEach, expect, it, vi } from "vitest";
import { desktop } from "./desktop";

const imageWidth = 247;
const imageHeight = 123;
const pauseMs = 1000;

function open() {
	vi.useFakeTimers();
	const canvas = document.createElement("canvas");
	const drawImage = vi.fn();
	Object.defineProperty(canvas, "getContext", { value: () => ({ drawImage }) });
	const decode = vi.fn<() => Promise<void>>().mockResolvedValue();
	Object.defineProperty(HTMLImageElement.prototype, "decode", {
		configurable: true,
		value: decode,
	});
	vi.spyOn(HTMLImageElement.prototype, "naturalWidth", "get").mockReturnValue(
		imageWidth,
	);
	vi.spyOn(HTMLImageElement.prototype, "naturalHeight", "get").mockReturnValue(
		imageHeight,
	);
	const next = vi.fn();
	const shown = vi.fn();
	const failed = vi.fn();
	const screen = desktop(canvas, { next, shown, failed });
	vi.advanceTimersToNextFrame();

	return {
		canvas,
		drawImage,
		decode,
		display: { next, shown, failed },
		screen,
	};
}

afterEach(() => {
	Reflect.deleteProperty(HTMLImageElement.prototype, "decode");
	vi.restoreAllMocks();
	vi.useRealTimers();
});

const picture = { generation: 3, image: "/9j/2Q==" };

it("描画後に初めて表示中の画面の世代を通知する", async () => {
	const {
		canvas,
		screen,
		display: { shown },
		drawImage,
	} = open();
	await screen.receive(picture);
	expect([canvas.width, canvas.height]).toEqual([imageWidth, imageHeight]);
	expect(drawImage).toHaveBeenCalledBefore(shown);
	expect(shown).toHaveBeenCalledWith(picture.generation);
});

it("描画待ちの間は次の画像を要求しない", async () => {
	const {
		display: { next },
		decode,
		screen,
	} = open();
	decode.mockReturnValue(
		new Promise<void>((resolve) => setTimeout(resolve, pauseMs)),
	);
	const drawing = screen.receive(picture);
	vi.advanceTimersByTime(pauseMs);
	expect(next).toHaveBeenCalledTimes(1);

	await drawing;
	vi.advanceTimersToNextFrame();
	expect(next).toHaveBeenCalledTimes(2);
});

it("復号中に切断したら前の画面を描かない", async () => {
	const { screen, drawImage } = open();
	const drawing = screen.receive(picture);
	screen.close();
	await drawing;
	expect(drawImage).not.toHaveBeenCalled();
});

it("復号に失敗したら次の画像を要求せず終了する", async () => {
	const {
		screen,
		decode,
		display: { failed, next },
	} = open();
	decode.mockRejectedValue(Error());
	await screen.receive(picture);
	vi.advanceTimersToNextFrame();
	expect(failed).toHaveBeenCalledOnce();
	expect(next).toHaveBeenCalledOnce();
});

it("画面変更前の古い世代を表示しない", async () => {
	const { screen, drawImage } = open();
	await screen.receive(picture);
	vi.advanceTimersToNextFrame();
	await screen.receive({ ...picture, generation: 2 });
	expect(drawImage).toHaveBeenCalledOnce();
});
