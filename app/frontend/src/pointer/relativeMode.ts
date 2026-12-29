import type { Session } from "../sessionState";
import { locked } from "./locked";

export function relativeMode(
	video: HTMLCanvasElement,
	session: Pick<Session, "relativeMouse" | "enabled" | "consent" | "login">,
) {
	return (
		session.relativeMouse === true &&
		session.enabled &&
		!session.consent &&
		!session.login &&
		locked(video)
	);
}
