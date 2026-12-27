export function parseId(value: string) {
	const text = value.trim().toUpperCase();
	const match =
		/^([ABCDEFGHJKMNPQRT]{4})-?([ABCDEFGHJKMNPQRT]{4})-?([ABCDEFGHJKMNPQRT]{4})$/.exec(
			text,
		);

	return match ? match.slice(1).join("-") : null;
}
