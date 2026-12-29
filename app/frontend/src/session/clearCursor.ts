export function clearCursor(video: HTMLCanvasElement) {
	video.style.removeProperty("cursor");
	const cursor = document.getElementById("hostCursor");

	if (cursor) {
		cursor.hidden = true;
	}
}
