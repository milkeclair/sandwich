import type { Session } from "../sessionState";
import type { Header } from "../sessionTypes";

import { observeRoute } from "./observeRoute";

export function readDisplay(
	session: Pick<
		Session,
		"count" | "edges" | "fineWheel" | "generation" | "route" | "screen"
	>,
	header: Pick<
		Header,
		"screen" | "generation" | "route" | "count" | "fineWheel" | "edges"
	>,
) {
	if (
		header.screen === session.screen &&
		header.generation === session.generation
	) {
		observeRoute(session, header.route);
		session.count = header.count;
		session.fineWheel = header.fineWheel === true;
		session.edges =
			Array.isArray(header.edges) && header.edges.length < header.count
				? header.edges
				: [];
	}
}
