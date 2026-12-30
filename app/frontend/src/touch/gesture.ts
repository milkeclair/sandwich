import { position } from "../pointer/position";
import { sendMotion } from "../pointer/sendMotion";
import type { Services } from "../sessionActions";
import type { Session } from "../sessionState";
import type { Point } from "../sessionTypes";
import { type Contacts, contact } from "./contact";
import { direct } from "./direct";
import { offset } from "./offset";
import { slide } from "./slide";
import type { surface } from "./surface";

type Target = Pick<Session, "position" | "wheel">;
type Surface = NonNullable<ReturnType<typeof surface>>["actions"];
type Options = {
	view: Surface;
	video: HTMLCanvasElement;
	mode: HTMLSelectElement;
	transmit: Services["transmit"];
};
type Press = {
	origin: Point;
	last: Point;
	start?: Point;
	moving?: boolean;
	dragging?: boolean;
	pinched?: boolean;
};
const center = 32768;
const slop = 5;

type Activity = {
	session: Target;
	options: Options;
	touches: Contacts;
	press?: Press;
};
function start(touch: Activity, event: PointerEvent) {
	const {
		touches,
		session,
		options: { video, view, transmit },
	} = touch;

	const point = view.point(event);
	touches.set(event.pointerId, point);

	if (touches.size === 1) {
		touch.press = {
			origin: point,
			last: point,
			start: position(video, event),
		};
		session.wheel = undefined;
	} else if (touch.press) {
		touch.press.pinched = true;

		if (touch.press.dragging) {
			transmit("reset");
			touch.press.dragging = false;
		}
	}
}

function track(touch: Activity, event: PointerEvent) {
	const { touches, session, options } = touch;
	const { view, mode } = options;
	const press = touch.press;

	if (!press || !touches.has(event.pointerId)) {
		return;
	}

	const point = view.point(event);

	if (touches.size === 2) {
		view.change(
			contact(touches, { id: event.pointerId, point }),
			mode.value === "pad"
				? (session.position ?? { x: center, y: center })
				: undefined,
		);

		return;
	}

	touches.set(event.pointerId, point);

	if (
		press.pinched ||
		(!press.moving &&
			Math.hypot(point.x - press.origin.x, point.y - press.origin.y) < slop)
	) {
		return;
	}

	if (mode.value === "pad") {
		slide(options, { session, press, point });
	} else {
		direct(options, { session, press, event });
	}

	press.moving = true;
	press.last = point;
}

function outside(view: Pick<Surface, "geometry">, at: Point) {
	const frame = view.geometry();
	const { x, y } = offset(at, frame);

	return x < 0 || y < 0 || x > frame.view.width || y > frame.view.height;
}

function tap(touch: Pick<Activity, "session" | "options">, start?: Point) {
	const {
		session,
		options: { video, mode, view, transmit },
	} = touch;
	const at =
		mode.value === "pad"
			? (session.position ?? { x: center, y: center })
			: start;

	if (at && mode.value === "pad" && outside(view, at)) {
		view.focus(at);

		return;
	}

	if (at) {
		session.position = at;
		view.paint(mode.value === "pad" ? session.position : undefined);
		sendMotion(session, { video, transmit, position: at, payload: at });
		transmit("button", { ...at, code: "left", down: true });
		transmit("button", { ...at, code: "left", down: false });
	}
}

export function gesture(session: Target, options: Options) {
	const { transmit } = options;
	const touches: Contacts = new Map();
	const touch: Activity = { touches, session, options };
	function up(event: PointerEvent) {
		const { press } = touch;

		if (!press || !touches.has(event.pointerId)) {
			return;
		}

		if (!press.pinched) {
			track(touch, event);
		}

		touches.delete(event.pointerId);

		if (!touches.size) {
			touch.press = undefined;
		}

		if (press.pinched || press.moving) {
			if (press.dragging && session.position) {
				transmit("button", { ...session.position, code: "left", down: false });
			}

			return;
		}

		tap(touch, press.start);
	}

	function cancel() {
		if (touch.press?.dragging) {
			transmit("reset");
		}

		touches.clear();
		touch.press = undefined;
	}

	return {
		down: (event: PointerEvent) => start(touch, event),
		move: (event: PointerEvent) => track(touch, event),
		up,
		cancel,
	};
}
