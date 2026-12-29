import { ime } from "./ime";

type Stroke = Pick<KeyboardEvent, "code"> &
	Partial<
		Pick<
			KeyboardEvent,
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

export function keyCode({
	type,
	code,
	key = "",
	isComposing,
	repeat,
	metaKey,
	altKey,
	ctrlKey,
}: Stroke) {
	// 同じ物理キーでもJISとUSでは記号が異なる。入力ごとにOSの現在の配列を使う。
	if (!isComposing && !metaKey && !ctrlKey && !altKey && mark(key)) {
		return key === "@" ? "At" : `Symbol:${key}`;
	}

	// 修飾キーより先に押したキーの解放はホストにも届ける。
	if (type === "keydown" && (metaKey || altKey)) {
		return "";
	}

	const mode = ime(code, key);

	if (mode) {
		return isComposing || repeat ? "" : mode;
	}

	// WindowsのWebView2では、英数字を押しても物理キーのcodeが空になることがある。
	if (code !== "" || isComposing) {
		return code;
	}

	if (/^[a-zA-Z]$/.test(key)) {
		return `Key${key.toUpperCase()}`;
	}

	if (/^[0-9]$/.test(key)) {
		return `Digit${key}`;
	}

	return "";
}
