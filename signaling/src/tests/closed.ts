export function closed(ws: WebSocket) {
	return new Promise<string>((resolve) => {
		ws.addEventListener("close", (event) => resolve(event.reason), {
			once: true,
		});
	});
}
