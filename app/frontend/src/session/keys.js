import { keyCode } from "../keyboard.mjs";

function accepted(session, { event, code }) {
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

export function bindKeys(connection, { video, stale, controlling, transmit }) {
	video.onblur = () => transmit("reset");
	window.addEventListener("blur", () => transmit("reset"));
	window.addEventListener("focus", () => {
		if (connection.current?.enabled && connection.current.role === "viewer") {
			video.focus();
		}
	});
	document.addEventListener("keydown", keyboard);
	document.addEventListener("keyup", keyboard);
	function keyboard(event) {
		if (stale(event) || !document.hasFocus() || document.hidden) {
			return;
		}

		if (
			event.target === document.body &&
			connection.current?.enabled &&
			connection.current.role === "viewer"
		) {
			video.focus();
		}

		if (!controlling()) {
			return;
		}

		event.preventDefault();
		const code = keyCode(event);

		if (code && accepted(connection.current, { event, code })) {
			transmit("key", { code, down: event.type === "keydown" });
		}
	}
}
