import type { Session } from "../sessionState";

type Stage =
	| "moveSeen"
	| "moveSent"
	| "moveWindow"
	| "moveStale"
	| "moveNoFocus"
	| "moveOutside"
	| "moveMerged"
	| "moveDragDrop"
	| "moveNoChannel";

export function countMove(
	session: Pick<Session, "metrics"> | null | undefined,
	stage: Stage,
) {
	const moves = session?.metrics?.source.moves;

	if (moves) {
		moves[stage] = (moves[stage] ?? 0) + 1;
	}
}
