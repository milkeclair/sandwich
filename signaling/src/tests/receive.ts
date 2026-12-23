export function receive(socket: WebSocket) {
	return new Promise<string>((resolve) => {
		socket.addEventListener("message", (event) => resolve(String(event.data)), {
			once: true,
		});
	});
}
