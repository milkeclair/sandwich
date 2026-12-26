export function content(
	video: Pick<HTMLCanvasElement, "getBoundingClientRect" | "width" | "height">,
) {
	const rect = video.getBoundingClientRect();
	const scale = Math.min(rect.width / video.width, rect.height / video.height);

	if (!Number.isFinite(scale) || scale <= 0) {
		return;
	}

	const width = video.width * scale;
	const height = video.height * scale;

	return {
		width,
		height,
		left: rect.left + (rect.width - width) / 2,
		top: rect.top + (rect.height - height) / 2,
	};
}
