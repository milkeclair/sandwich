import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { Point } from "../sessionTypes";
import { placeCursor } from "./placeCursor";

type Motion = Pick<Services, "video" | "transmit"> & {
	position: Point | undefined;
	payload: Point & { relative?: boolean };
};

export function sendMotion(
	session: Pick<
		Session,
		"position" | "cursorSync" | "consent" | "enabled" | "moveId"
	>,
	{ video, transmit, position, payload }: Motion,
) {
	if (position) {
		session.position = position;
	}

	if (position && session.cursorSync && !session.consent && session.enabled) {
		session.moveId = (session.moveId ?? 0) + 1;
		placeCursor(video, position);
		transmit("move", { ...payload, motion: session.moveId });
	} else {
		transmit("move", payload);
	}
}
