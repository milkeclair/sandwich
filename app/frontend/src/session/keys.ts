import { keyCode } from "../keyboard";
import type { Controls, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

type BindKeysOptions = {
	video: HTMLCanvasElement;
	stale: Controls["stale"];
	controlling: Controls["controlling"];
	transmit: Services["transmit"];
};

function accepted(
	session: Pick<Session, "keys">,
	{ event, code }: { event: KeyboardEvent; code: string },
) {
	session.keys ??= new Set();
	const { keys } = session;

	if (event.type !== "keydown") {
		return keys.delete(code);
	}

	// 切り替え中もOSのキーリピートは続くため、今の画面で押し始めたキーだけを送る。
	if (event.repeat && !keys.has(code)) {
		return false;
	}

	keys.add(code);

	return true;
}

function tap(code: string) {
	return (
		code === "At" ||
		code.startsWith("Symbol:") ||
		code === "IMEOn" ||
		code === "IMEOff"
	);
}

export function bindKeys(
	connection: Pick<Connection, "current">,
	{ video, stale, controlling, transmit }: BindKeysOptions,
) {
	video.onblur = () => transmit("reset");
	window.addEventListener("blur", () => transmit("reset"));
	document.addEventListener("keydown", keyboard);
	document.addEventListener("keyup", keyboard);
	function keyboard(event: KeyboardEvent) {
		if (stale(event) || !document.hasFocus() || document.hidden) {
			return;
		}

		if (connection.current?.touchOnly || !controlling(event)) {
			return;
		}

		event.preventDefault();
		const code = keyCode(event);

		if (tap(code)) {
			if (event.type === "keydown") {
				press(transmit, code);
			}

			return;
		}

		if (
			code &&
			connection.current &&
			accepted(connection.current, { event, code })
		) {
			transmit("key", { code, down: event.type === "keydown" });
		}
	}
}

function press(transmit: Services["transmit"], code: string) {
	if (window.sandwichIme && (code === "IMEOn" || code === "IMEOff")) {
		return window.sandwichIme(code);
	}

	transmit("key", { code, down: true });
	transmit("key", { code, down: false });
}
