import { cursorIcon } from "./cursorIcon";
export function clearCursor(video: HTMLCanvasElement) {
	video.removeAttribute("data-synced");
	video.style.removeProperty("cursor");
	const cursor = document.getElementById("hostCursor");

	if (cursor) {
		cursor.hidden = true;
		cursorIcon(cursor, "-");
	}
}
