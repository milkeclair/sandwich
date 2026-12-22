const lastGroup = 4;
const digestBytes = 6;

export function deviceId(hash: ArrayBuffer) {
	const alphabet = "ABCDEFGHJKMNPQRT";
	const letters = Array.from(
		new Uint8Array(hash, 0, digestBytes),
		(byte) => alphabet[byte >> 4] + alphabet[byte & 15],
	);

	return [
		letters.slice(0, 2),
		letters.slice(2, lastGroup),
		letters.slice(lastGroup),
	]
		.map((part) => part.join(""))
		.join("-");
}
