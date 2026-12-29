import { content } from "../pointer/content";
import type { Session } from "../sessionState";

type CursorPacket = {
	cursor: boolean;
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
		"screen" | "generation" | "cursorSync" | "enabled" | "consent"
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
	const viewport = video.parentElement;
	const box = content(video);

	if (
		!cursor ||
		!viewport ||
		!box ||
		!valid(packet.x) ||
		!valid(packet.y) ||
		typeof packet.cursor !== "boolean"
	) {
		return;
	}

	const rect = viewport.getBoundingClientRect();
	const x =
		box.left -
		rect.left +
		viewport.scrollLeft +
		(packet.x / maximum) * box.width;
	const y =
		box.top - rect.top + viewport.scrollTop + (packet.y / maximum) * box.height;
	video.style.cursor = "none";
	cursor.hidden = !packet.cursor;
	cursor.style.transform = `translate3d(${x}px,${y}px,0)`;
}
