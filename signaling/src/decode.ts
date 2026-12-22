export function decode(value: string) {
	const text = atob(value.replaceAll("-", "+").replaceAll("_", "/"));

	if (
		btoa(text).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "") !==
		value
	) {
		throw Error();
	}

	return Uint8Array.from(text, (char) => char.charCodeAt(0));
}
