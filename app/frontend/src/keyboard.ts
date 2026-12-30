import { ime } from "./ime";

type Stroke = Pick<KeyboardEvent, "code"> &
	Partial<
		Pick<
			KeyboardEvent,
			| "location"
			| "repeat"
			| "type"
			| "key"
			| "isComposing"
			| "metaKey"
			| "altKey"
			| "ctrlKey"
		>
	>;
function mark(key: string) {
	return /^[!-/:-@[-`{-~¥]$/u.test(key);
}

const macKeys = new Map([
	["MetaLeft", "ControlLeft"],
	["MetaRight", "ControlRight"],
	["ControlLeft", "MetaLeft"],
	["ControlRight", "MetaRight"],
]);

type Route = { source: string; target: string | undefined };

function modifier(event: Stroke) {
	if (event.code && event.code !== "Unidentified") {
		return event.code;
	}

	const name = event.key === "OS" ? "Meta" : event.key;
	const right = 2;

	if (name && /^(Shift|Control|Alt|Meta)$/.test(name)) {
		return name + (event.location === right ? "Right" : "Left");
	}

	return event.code;
}

function exchange(route?: Route) {
	return (
		(route?.source === "darwin" && route.target === "windows") ||
		(route?.source === "windows" && route.target === "darwin")
	);
}

function localShortcut(event: Stroke, route?: Route) {
	if (event.type !== "keydown" || exchange(route)) {
		return false;
	}

	return (
		event.metaKey ||
		(event.altKey && route?.target !== "windows" && route?.target !== "darwin")
	);
}

export function keyCode(event: Stroke, route?: Route) {
	const code = modifier(event);
	const { key = "", isComposing, repeat, metaKey, altKey, ctrlKey } = event;

	// 同じ物理キーでもJISとUSでは記号が異なる。入力ごとにOSの現在の配列を使う。
	if (!isComposing && !metaKey && !ctrlKey && !altKey && mark(key)) {
		return key === "@" ? "At" : `Symbol:${key}`;
	}

	// 修飾キーより先に押したキーの解放はホストにも届ける。
	if (localShortcut(event, route)) {
		return "";
	}

	const mode = ime(code, key);

	if (mode) {
		return isComposing || repeat ? "" : mode;
	}

	// WindowsのWebView2では、英数字を押しても物理キーのcodeが空になることがある。
	if (code !== "" || isComposing) {
		return exchange(route) ? (macKeys.get(code) ?? code) : code;
	}

	return fromCharacter(key);
}

function fromCharacter(key: string) {
	if (/^[a-zA-Z]$/.test(key)) {
		return `Key${key.toUpperCase()}`;
	}

	if (/^[0-9]$/.test(key)) {
		return `Digit${key}`;
	}

	return "";
}
