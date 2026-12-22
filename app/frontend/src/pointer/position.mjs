const maximum = 65535;

export function position(video, event) {
	const rect = video.getBoundingClientRect();
	const scale = Math.min(rect.width / video.width, rect.height / video.height);

	if (!Number.isFinite(scale) || !scale) {
		return;
	}

	const width = video.width * scale,
		height = video.height * scale;
	const x = (event.clientX - rect.left - (rect.width - width) / 2) / width;
	const y = (event.clientY - rect.top - (rect.height - height) / 2) / height;

	if (x < 0 || x > 1 || y < 0 || y > 1) {
		return;
	}

	return { x: Math.round(x * maximum), y: Math.round(y * maximum) };
}
