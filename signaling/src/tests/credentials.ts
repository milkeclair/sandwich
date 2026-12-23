import { deviceId } from "../deviceId";

const isExtractable = true;
function encode(bytes: ArrayBuffer) {
	return btoa(String.fromCharCode(...new Uint8Array(bytes)))
		.replaceAll("+", "-")
		.replaceAll("/", "_")
		.replaceAll("=", "");
}

export async function credentials() {
	const pair = await crypto.subtle.generateKey("Ed25519", isExtractable, [
		"sign",
		"verify",
	]);

	if (!("publicKey" in pair)) {
		throw Error();
	}

	const raw = await crypto.subtle.exportKey("raw", pair.publicKey);

	if (!(raw instanceof ArrayBuffer)) {
		throw Error();
	}

	const key = encode(raw);
	const id = deviceId(await crypto.subtle.digest("SHA-256", raw));
	const { privateKey } = pair;

	async function sign(message: string) {
		return encode(
			await crypto.subtle.sign(
				"Ed25519",
				privateKey,
				new TextEncoder().encode(message),
			),
		);
	}

	return { key, id, sign };
}
