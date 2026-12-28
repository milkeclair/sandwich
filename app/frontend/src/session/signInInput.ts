import { position } from "../pointer/position";

type Action =
	| { kind: "key"; code: string }
	| { kind: "text"; text: string }
	| { kind: "click" | "move"; point: { x: number; y: number } };

const navigation = new Set([
	"Backspace",
	"Tab",
	"Enter",
	"Escape",
	"Home",
	"End",
	"ArrowLeft",
	"ArrowUp",
	"ArrowRight",
	"ArrowDown",
	"Delete",
]);

type Controls = { ready: () => boolean; send: (action: Action) => void };

function keyInput(video: HTMLCanvasElement, { ready, send }: Controls) {
	return (event: KeyboardEvent) => {
		if (
			!ready() ||
			document.activeElement !== video ||
			event.defaultPrevented ||
			event.isComposing ||
			event.metaKey ||
			((event.ctrlKey || event.altKey) && !event.getModifierState("AltGraph"))
		) {
			return;
		}

		if (navigation.has(event.key)) {
			event.preventDefault();
			send({ kind: "key", code: event.key });
		} else if ([...event.key].length === 1) {
			event.preventDefault();
			send({ kind: "text", text: event.key });
		}
	};
}

export function signInInput(
	video: HTMLCanvasElement,
	{ ready, send }: Controls,
) {
	const listeners = new AbortController();
	const options = { signal: listeners.signal };
	const motion = { frame: 0 };
	video.addEventListener("keydown", keyInput(video, { ready, send }), options);

	video.addEventListener(
		"pointermove",
		(event) => {
			cancelAnimationFrame(motion.frame);
			const point = position(video, event);

			if (point && ready()) {
				motion.frame = requestAnimationFrame(() => {
					if (ready()) {
						send({ kind: "move", point });
					}
				});
			}
		},
		options,
	);

	video.addEventListener(
		"click",
		(event) => {
			if (!ready() || event.button !== 0) {
				return;
			}

			const point = position(video, event);

			if (point) {
				cancelAnimationFrame(motion.frame);
				video.focus({ preventScroll: true });
				send({ kind: "click", point });
			}
		},
		options,
	);

	return () => {
		listeners.abort();
		cancelAnimationFrame(motion.frame);
	};
}
