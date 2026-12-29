const on = new Set([
	"Convert",
	"KanaMode",
	"Lang1",
	"Kana",
	"Hiragana",
	"HiraganaKatakana",
	"IMEOn",
]);
const off = new Set(["NonConvert", "Lang2", "Eisu", "Alphanumeric", "IMEOff"]);

export function ime(code: string, key: string) {
	const name = code && code !== "Unidentified" ? code : key;

	if (on.has(name)) {
		return "IMEOn";
	}

	if (off.has(name)) {
		return "IMEOff";
	}

	return "";
}
