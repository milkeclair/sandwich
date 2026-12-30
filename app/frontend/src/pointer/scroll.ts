import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";

const step = 120;
const linesPerStep = 3;
const line = step / linesPerStep;
const pauseMs = 200;

function distance(event: WheelEvent) {
	switch (event.deltaMode) {
		case WheelEvent.DOM_DELTA_PIXEL:
			return Math.abs(event.deltaY);
		case WheelEvent.DOM_DELTA_LINE:
			return Math.abs(event.deltaY) * line;
		case WheelEvent.DOM_DELTA_PAGE:
			return step;
		default:
			return 0;
	}
}

export function scroll(
	session: Pick<Session, "fineWheel" | "wheel">,
	{ event, platform }: { event: WheelEvent; platform?: Services["platform"] },
) {
	const direction = -Math.sign(event.deltaY);

	if (!session.fineWheel && platform !== "darwin") {
		return { y: direction * step };
	}

	const amount = distance(event);

	if (!Number.isFinite(amount) || !amount) {
		return;
	}

	// 旧版や1目盛り単位の接続先には端数を送ると入力自体を拒否される。
	const unit = session.fineWheel ? 1 : step;
	const wheel = session.wheel;

	if (!wheel) {
		return;
	}

	const carry =
		wheel.direction === direction &&
		event.timeStamp - (wheel.time ?? 0) < pauseMs
			? (wheel.remainder ?? 0)
			: 0;
	const total = carry + Math.min(amount, step);
	const delta = Math.floor(total / unit) * unit;
	wheel.direction = direction;
	wheel.time = event.timeStamp;
	wheel.remainder = total - delta;

	if (delta === 0) {
		return;
	}

	const y = direction * delta;

	return session.fineWheel ? { y, code: "pixel" } : { y };
}
