const size = 16;
const version = 6;
const variant = 8;
const timeMid = 4;
const node = 10;

const separators = new Set([timeMid, version, variant, node]);
const radix = 16;

const width = 2;

// WebViewの起動元によってはcrypto.randomUUIDが提供されない。
export function identifier() {
	const bytes = crypto.getRandomValues(new Uint8Array(size));
	bytes[version] = (bytes[version] & 0x0f) | 0x40;
	bytes[variant] = (bytes[variant] & 0x3f) | 0x80;

	return Array.from(
		bytes,
		(byte, index) =>
			(separators.has(index) ? "-" : "") +
			byte.toString(radix).padStart(width, "0"),
	).join("");
}
