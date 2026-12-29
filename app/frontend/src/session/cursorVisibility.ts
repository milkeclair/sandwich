export function cursorVisibility(
	video: HTMLCanvasElement,
	{ isActive }: { isActive: boolean },
) {
	const cursor = document.getElementById("hostCursor");

	if (!cursor || !video.hasAttribute("data-synced")) {
		return;
	}

	const viewing = isActive && document.activeElement === video && !video.hidden;
	cursor.style.visibility = viewing ? "visible" : "hidden";

	if (viewing) {
		video.style.cursor = "none";
	} else {
		video.style.removeProperty("cursor");
	}
}
