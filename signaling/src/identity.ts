import { z } from "zod";
import { encoded } from "./negotiation";

const lastGroup = 4;
const nameLimit = 32;
const digestBytes = 6;

export function decode(value: string) {
	const text = atob(value.replaceAll("-", "+").replaceAll("_", "/"));

	if (
		btoa(text).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "") !==
		value
	) {
		throw Error();
	}

	return Uint8Array.from(text, (c) => c.charCodeAt(0));
}

export const proof = z.object({
	type: z.literal("proof"),
	viewerRevocation: z.boolean().optional(),
	lease: z.boolean().optional(),
	commitment: encoded.optional(),
	nonce: z.uuid(),
	name: z
		.string()
		.max(nameLimit)
		.regex(/^[^\p{Cc}\p{Cf}]*$/u)
		.optional(),
	key: z.string().regex(/^[A-Za-z0-9_-]{43}$/),
	signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
});
export function deviceID(hash: ArrayBuffer) {
	const alphabet = "ABCDEFGHJKMNPQRT";
	const letters = Array.from(
		new Uint8Array(hash, 0, digestBytes),
		(b) => alphabet[b >> 4] + alphabet[b & 15],
	);

	return [
		letters.slice(0, 2),
		letters.slice(2, lastGroup),
		letters.slice(lastGroup),
	]
		.map((part) => part.join(""))
		.join("-");
}

export async function verifyDevice(
	raw: unknown,
	s: { origin: string; role: "host" | "viewer"; target: string; nonce: string },
) {
	const m = proof.parse(raw);
	const bytes = decode(m.key);
	const key = await crypto.subtle.importKey("raw", bytes, "Ed25519", false, [
		"verify",
	]);
	const input = new TextEncoder().encode(
		"sandwich/registration/v1/" +
			s.origin +
			s.role +
			"/" +
			s.target +
			"/" +
			s.nonce,
	);

	if (
		!(await crypto.subtle.verify("Ed25519", key, decode(m.signature), input))
	) {
		throw Error();
	}

	const hash = await crypto.subtle.digest("SHA-256", bytes);
	const id = deviceID(hash);

	return { id, proof: m };
}
