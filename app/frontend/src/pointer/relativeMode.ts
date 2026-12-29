import type { Session } from "../sessionState";
import { locked } from "./locked";

export function relativeMode(
	video: HTMLCanvasElement,
	session: Pick<Session, "header" | "enabled" | "consent" | "login">,
) {
	return (
		session.header?.relativeMouse === true &&
		session.enabled &&
		!session.consent &&
		!session.login &&
		locked(video)
	);
}
