import { content } from "./content";

const maximum = 65535;

export function position(
	video: Parameters<typeof content>[0],
	event: Pick<MouseEvent, "clientX" | "clientY">,
) {
	const box = content(video);

	if (!box) {
		return;
	}

	const x = (event.clientX - box.left) / box.width;
	const y = (event.clientY - box.top) / box.height;

	if (x < 0 || x > 1 || y < 0 || y > 1) {
		return;
	}

	return { x: Math.round(x * maximum), y: Math.round(y * maximum) };
}
