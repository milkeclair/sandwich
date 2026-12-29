import type { Connection } from "../sessionState";

export function viewerFocused(
	connection: Pick<Connection, "current">,
	video: HTMLCanvasElement,
) {
	const session = connection.current;

	return Boolean(
		session?.enabled &&
			session.role === "viewer" &&
			!session.consent &&
			!video.hidden &&
			video.isConnected &&
			document.activeElement === video &&
			document.hasFocus() &&
			!document.hidden,
	);
}
