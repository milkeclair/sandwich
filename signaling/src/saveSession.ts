import type { State } from "./connection";
export function saveSession(ws: WebSocket, session: State) {
	ws.serializeAttachment({
		...session.endpoint,
		...session.phase,
		...session.auth,
		...session.features,
	});
}
