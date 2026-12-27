import { vi } from "vitest";
export function layout(
	video: HTMLCanvasElement,
	size: { width: number; height: number },
) {
	const parent = video.parentElement;

	if (!parent) {
		throw Error();
	}

	const { width, height } = size;
	const sourceWidth = 1600;
	const sourceHeight = 900;
	const bounds = () => new DOMRect(0, 0, width, height);
	parent.getBoundingClientRect = bounds;
	parent.setPointerCapture = vi.fn();
	video.getBoundingClientRect = bounds;
	video.width = sourceWidth;
	video.height = sourceHeight;
	video.hidden = false;
}
