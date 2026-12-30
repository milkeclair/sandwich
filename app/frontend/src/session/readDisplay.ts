import type { Session } from "../sessionState";
import type { Header } from "../sessionTypes";

import { observeRoute } from "./observeRoute";

export function readDisplay(
	session: Pick<
		Session,
		| "cursorSync"
		| "embeddedCursor"
		| "count"
		| "edges"
		| "fineWheel"
		| "relativeMouse"
		| "touchOnly"
		| "generation"
		| "route"
		| "screen"
	>,
	header: Pick<
		Header,
		| "cursorSync"
		| "embeddedCursor"
		| "screen"
		| "generation"
		| "route"
		| "count"
		| "fineWheel"
		| "relativeMouse"
		| "touchOnly"
		| "edges"
	>,
) {
	if (
		header.screen === session.screen &&
		header.generation === session.generation
	) {
		observeRoute(session, header.route);
		session.count = header.count;
		session.embeddedCursor = header.embeddedCursor === true;
		session.cursorSync = header.cursorSync === true && !session.embeddedCursor;
		session.touchOnly = header.touchOnly === true;
		session.relativeMouse = header.relativeMouse === true;
		session.fineWheel = header.fineWheel === true;
		session.edges =
			Array.isArray(header.edges) && header.edges.length < header.count
				? header.edges
				: [];
	}
}
