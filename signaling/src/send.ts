export function send(ws: WebSocket, value: object) {
	ws.send(JSON.stringify(value));
}
