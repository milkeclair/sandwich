import { keyCode } from "../keyboard";
import type { Controls, Services } from "../sessionActions";
import type { Connection, Session } from "../sessionState";

type BindKeysOptions = {
	platform: string;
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
	{ video, stale, controlling, transmit, platform }: BindKeysOptions,
) {
	video.onblur = () => transmit("reset");
	window.addEventListener("blur", () => transmit("reset"));
	document.addEventListener("keydown", keyboard);
	document.addEventListener("keyup", keyboard);
	function canSend(event: KeyboardEvent) {
		return (
			!stale(event) &&
			document.hasFocus() &&
			!document.hidden &&
			!connection.current?.touchOnly &&
			controlling(event)
		);
	}

	function keyboard(event: KeyboardEvent) {
		if (!canSend(event)) {
			return;
		}

		event.preventDefault();
		const session = connection.current;
		const target = session?.header?.keyPlatform;
		const code = keyCode(event, { source: platform, target });

		if (tap(code)) {
			if (event.type === "keydown") {
				press(transmit, code);
			}

			return;
		}

		if (!code || !session || !accepted(session, { event, code })) {
			return;
		}

		if (platform === "darwin" && commandReleased(event)) {
			releaseShortcut(session.keys, transmit);
		}

		transmit("key", { code, down: event.type === "keydown" });
	}
}

function commandReleased(event: KeyboardEvent) {
	return (
		event.type === "keyup" && event.code.startsWith("Meta") && !event.metaKey
	);
}

function press(transmit: Services["transmit"], code: string) {
	if (window.sandwichIme && (code === "IMEOn" || code === "IMEOff")) {
		return window.sandwichIme(code);
	}

	transmit("key", { code, down: true });
	transmit("key", { code, down: false });
}

// macOSではCommandを押したまま文字を離すとWebKitにkeyupが届かないことがある。
function releaseShortcut(
	keys: Set<string> | undefined,
	transmit: Services["transmit"],
) {
	for (const code of keys ?? []) {
		if (!/^(Shift|Control|Alt|Meta)(Left|Right)$/.test(code)) {
			keys?.delete(code);
			transmit("key", { code, down: false });
		}
	}
}
