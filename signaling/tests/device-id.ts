const digestBytes = 6;

export function formatId(hash: Buffer) {
	const hex = hash.toString("hex", 0, digestBytes);
	const letters = hex.replace(
		/./g,
		(digit) => "ABCDEFGHJKMNPQRT"[Number.parseInt(digit, 16)],
	);

	return letters.match(/.{4}/g)?.join("-") ?? "";
}
