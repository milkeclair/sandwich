export function option(text: string, value: string) {
	return Object.assign(document.createElement("option"), { text, value });
}
