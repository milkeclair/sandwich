import { decode } from "./decode";

const isExtractable = false;
export async function verifySignature(
	bytes: Uint8Array<ArrayBuffer>,
	{ message, signature }: { message: string; signature: string },
) {
	const key = await crypto.subtle.importKey(
		"raw",
		bytes,
		"Ed25519",
		isExtractable,
		["verify"],
	);

	return crypto.subtle.verify(
		"Ed25519",
		key,
		decode(signature),
		new TextEncoder().encode(message),
	);
}
