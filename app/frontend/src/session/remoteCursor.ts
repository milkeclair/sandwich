import { locked } from "../pointer/locked";
import { placeCursor } from "../pointer/placeCursor";
import type { Session } from "../sessionState";
import { cursorIcon } from "./cursorIcon";
import { cursorVisibility } from "./cursorVisibility";

type CursorPacket = {
	cursor: boolean;
	ack?: number;
	icon?: string;
	generation: number;
	screen: number;
	x: number;
	y: number;
};

const maximum = 65535;

function valid(axis: number) {
	return Number.isInteger(axis) && axis >= 0 && axis <= maximum;
}

export function remoteCursor(
	session: Pick<
		Session,
		| "screen"
		| "generation"
		| "cursorSync"
		| "enabled"
		| "consent"
		| "moveId"
		| "position"
	>,
	{ video, packet }: { video: HTMLCanvasElement; packet: CursorPacket },
) {
	if (
		!session.cursorSync ||
		!session.enabled ||
		session.consent ||
		packet.generation !== session.generation ||
		packet.screen !== session.screen
	) {
		return;
	}

	const cursor = document.getElementById("hostCursor");

	if (
		!cursor ||
		!valid(packet.x) ||
		!valid(packet.y) ||
		typeof packet.cursor !== "boolean"
	) {
		return;
	}

	cursorIcon(cursor, packet.icon);

	// 送信済みの移動より前の応答で、手元の矢印を巻き戻さない。
	if (
		packet.ack !== undefined &&
		session.moveId !== undefined &&
		packet.ack !== session.moveId
	) {
		return;
	}

	video.dataset.synced = "true";
	document.getElementById("touchCursor")?.setAttribute("hidden", "");
	cursorVisibility(video, { isActive: document.hasFocus() });
	cursor.hidden = !packet.cursor;

	if (!packet.cursor) {
		return;
	}

	placeCursor(video, packet);

	if (locked(video) || window.sandwichAndroid) {
		session.position = { x: packet.x, y: packet.y };
	}
}
