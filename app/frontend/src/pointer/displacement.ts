import type { Session } from "../sessionState";

const maximum = 32767;

export function displacement(
	session: Pick<Session, "fraction">,
	event: Pick<MouseEvent, "movementX" | "movementY">,
) {
	const horizontal = (session.fraction?.x ?? 0) + event.movementX;
	const vertical = (session.fraction?.y ?? 0) + event.movementY;
	const x = Math.trunc(horizontal);
	const y = Math.trunc(vertical);

	if (
		!Number.isFinite(x) ||
		!Number.isFinite(y) ||
		Math.abs(x) > maximum ||
		Math.abs(y) > maximum
	) {
		return;
	}

	// トラックパッドの小数分は次の移動に足し、方向を変えたときにも距離を保つ。
	session.fraction = { x: horizontal - x, y: vertical - y };

	if (x !== 0 || y !== 0) {
		return { relative: true, x, y };
	}
}
