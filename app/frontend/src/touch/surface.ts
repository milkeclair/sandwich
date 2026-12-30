import { option } from "../option";
import type { Point } from "../sessionTypes";
import { constrain, type Lens } from "./constrain";
import { follow } from "./follow";
import { offset } from "./offset";
import { pinch } from "./pinch";

const half = 0.5;
const percent = 100;
export function surface(video: HTMLCanvasElement, zoom: HTMLSelectElement) {
	const parent = video.parentElement;
	const cursor = document.querySelector<HTMLElement>("#touchCursor");

	if (!parent || !cursor) {
		return;
	}

	const lens: Lens = { zoom: 1, x: 0, y: 0 };
	const custom = option("", "pinch");
	custom.hidden = true;
	zoom.add(custom);
	parent.dataset.touch = "true";

	const { geometry, paint, point } = display({ video, parent, cursor, lens });
	function focus(at: Point) {
		Object.assign(lens, follow(geometry(), at));
		paint(at);
	}

	function scale() {
		const factor = Number(zoom.value) / percent;

		if (!Number.isFinite(factor)) {
			return;
		}

		Object.assign(lens, { zoom: factor, x: 0, y: 0 });
		paint();
	}

	function change(delta: Parameters<typeof pinch>[1], at?: Point) {
		Object.assign(lens, pinch(geometry(), delta));
		const value = Math.round(lens.zoom * percent);
		custom.text = `${value}%`;
		zoom.value = Array.from(zoom.options).some(
			(item) => item.value === String(value),
		)
			? String(value)
			: custom.value;
		paint(at);
	}

	return { parent, scale, actions: { geometry, paint, focus, change, point } };
}

function display({
	video,
	parent,
	cursor,
	lens,
}: {
	video: HTMLCanvasElement;
	parent: HTMLElement;
	cursor: HTMLElement;
	lens: Lens;
}) {
	function geometry() {
		const { width, height } = parent.getBoundingClientRect();
		const ratio = Math.min(width / video.width, height / video.height);

		return {
			view: {
				width,
				height,
				image: { x: video.width * ratio, y: video.height * ratio },
			},
			lens,
		};
	}

	function paint(at?: Point) {
		const frame = geometry();

		if (
			!frame.view.width ||
			!frame.view.height ||
			!video.width ||
			!video.height ||
			video.hidden
		) {
			cursor.hidden = true;

			return;
		}

		Object.assign(lens, constrain(frame.view, lens));
		video.style.transform = `translate(${lens.x}px,${lens.y}px) scale(${lens.zoom})`;
		cursor.hidden = !at || video.hasAttribute("data-synced");

		if (at) {
			const point = offset(at, frame);
			cursor.style.transform = `translate(${point.x}px,${point.y}px)`;
		}
	}

	function point(event: PointerEvent) {
		const box = parent.getBoundingClientRect();

		return {
			x: event.clientX - box.left - box.width * half,
			y: event.clientY - box.top - box.height * half,
		};
	}

	return { geometry, paint, point };
}
