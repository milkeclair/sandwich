// @vitest-environment happy-dom
import { expect, it, vi } from "vitest";
import { cursorIcon } from "./cursorIcon";

const size = 32;
const channels = 4;
const pixels = size * size * channels;

it("カーソル画像のクリック位置を座標に合わせる", () => {
	const cursor = document.createElement("span");
	const context = {
		createImageData: () => new ImageData(size, size),
		putImageData: vi.fn(),
	};
	const canvas = document.createElement("canvas");
	Object.defineProperty(canvas, "getContext", { value: () => context });
	const create = vi
		.spyOn(document, "createElement")
		.mockReturnValueOnce(canvas);

	try {
		cursorIcon(cursor, btoa(`\x05\x08${"\xff".repeat(pixels)}`));
		expect(cursor.firstChild).toBe(canvas);
		expect(canvas.style.transform).toBe("translate(-5px,-8px)");
	} finally {
		create.mockRestore();
	}
});

it("大きすぎる画像を取り込まない", () => {
	const cursor = document.createElement("span");
	cursorIcon(cursor, btoa("a".repeat(pixels * 2)));
	expect(cursor.firstChild).toBeNull();
});
