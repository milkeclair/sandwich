type Stroke = Pick<KeyboardEvent, "code"> &
	Partial<
		Pick<KeyboardEvent, "type" | "key" | "isComposing" | "metaKey" | "altKey">
	>;
export function keyCode({
	type,
	code,
	key = "",
	isComposing,
	metaKey,
	altKey,
}: Stroke) {
	// JISの専用キーとUSのShift+2は、相手の配列に依存しない同じ文字として送る。
	if (key === "@" && !isComposing && !metaKey) {
		return "At";
	}

	// 修飾キーより先に押したキーの解放はホストにも届ける。
	if (type === "keydown" && (metaKey || altKey)) {
		return "";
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
