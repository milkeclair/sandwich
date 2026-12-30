import type { Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";
import { gesture } from "./gesture";
import { surface } from "./surface";

const center = 32768;
type TouchOptions = Pick<Services, "video" | "zoom" | "transmit">;
type Binding = {
	session: Session;
	generation?: number;
	input: ReturnType<typeof gesture>;
};

function capture(parent: HTMLElement, handle: (event: PointerEvent) => void) {
	function route(event: PointerEvent) {
		if (event.pointerType !== "touch") {
			return;
		}

		event.stopPropagation();
		event.preventDefault();
		handle(event);
	}

	parent.addEventListener("pointerdown", route, { capture: true });
	parent.addEventListener("pointermove", route, { capture: true });
	parent.addEventListener("pointerup", route, { capture: true });
	parent.addEventListener("pointercancel", route, { capture: true });
}

function available(session: Session | undefined | null, event: PointerEvent) {
	return (
		session?.enabled &&
		session.role === "viewer" &&
		!document.hidden &&
		event.timeStamp > (session.inputSince ?? -1)
	);
}

export function bindTouch(
	connection: Pick<Connection, "current">,
	{ video, zoom, transmit }: TouchOptions,
) {
	const view = surface(video, zoom);
	const mode = document.querySelector<HTMLSelectElement>("#touchMode");

	if (!view || !mode) {
		return;
	}

	document.querySelector("#touchControl")?.removeAttribute("hidden");
	const contact: { binding?: Binding } = {};

	function reset() {
		const binding = contact.binding;

		if (
			binding &&
			binding.session === connection.current &&
			binding.generation === binding.session.generation
		) {
			binding.input.cancel();
		}

		contact.binding = undefined;
	}

	listen(
		{ connection, parent: view.parent, contact, reset },
		{ view: view.actions, video, mode, transmit },
	);

	function redraw() {
		reset();
		const session = connection.current;
		view?.actions.paint(
			mode?.value === "pad"
				? (session?.position ?? { x: center, y: center })
				: undefined,
		);
	}

	mode.onchange = redraw;
	window.addEventListener("resize", redraw);
	window.addEventListener("blur", reset);
	new MutationObserver(redraw).observe(video, {
		attributes: true,
		attributeFilter: ["hidden", "width", "height"],
	});

	return () => {
		reset();
		view.scale();
		redraw();
	};
}

type Touch = Parameters<typeof gesture>[1];
type Input = {
	connection: Pick<Connection, "current">;
	parent: HTMLElement;
	contact: { binding?: Binding };
	reset: () => void;
};

function listen({ connection, parent, contact, reset }: Input, options: Touch) {
	const { video } = options;
	capture(parent, (event) => {
		const session = connection.current;

		if (
			!session ||
			!available(session, event) ||
			session.consent ||
			session.protocol === "physical-signin" ||
			video.hidden ||
			event.type === "pointercancel"
		) {
			reset();

			return;
		}

		if (event.type === "pointerdown") {
			press({ session, contact, options, parent }, event);

			return;
		}

		const binding = contact.binding;

		if (
			!binding ||
			binding.session !== session ||
			binding.generation !== session.generation
		) {
			return;
		}

		if (event.type === "pointermove") {
			binding.input.move(event);
		} else if (event.type === "pointerup") {
			binding.input.up(event);
		}
	});
}

function press(
	{
		session,
		parent,
		contact,
		options,
	}: {
		parent: HTMLElement;
		session: Session;
		contact: Input["contact"];
		options: Touch;
	},
	event: PointerEvent,
) {
	const { video } = options;

	video.focus({ preventScroll: true });

	if (
		contact.binding?.session !== session ||
		contact.binding.generation !== session.generation
	) {
		contact.binding = {
			session,
			generation: session.generation,
			input: gesture(session, options),
		};
	}

	parent.setPointerCapture(event.pointerId);
	contact.binding.input.down(event);
}
