export function locked(video: HTMLCanvasElement) {
	return (
		document.pointerLockElement === video || video.hasAttribute("data-locked")
	);
}
