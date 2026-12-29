import type { Session } from "../sessionState";
import type { Header } from "../sessionTypes";

import { observeRoute } from "./observeRoute";

export function readDisplay(
	session: Pick<
		Session,
		| "cursorSync"
		| "count"
		| "edges"
		| "fineWheel"
		| "generation"
		| "route"
		| "screen"
	>,
	header: Pick<
		Header,
		| "cursorSync"
		| "screen"
		| "generation"
		| "route"
		| "count"
		| "fineWheel"
		| "edges"
	>,
) {
	if (
		header.screen === session.screen &&
		header.generation === session.generation
	) {
		observeRoute(session, header.route);
		session.count = header.count;
		session.cursorSync = header.cursorSync === true && !window.sandwichAndroid;
		session.fineWheel = header.fineWheel === true;
		session.edges =
			Array.isArray(header.edges) && header.edges.length < header.count
				? header.edges
				: [];
	}
}
