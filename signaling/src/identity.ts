import { z } from "zod";
import { decode } from "./decode";
import { deviceId } from "./deviceId";
import { encoded } from "./encoded";

const nameLimit = 32;
const isExtractable = false;

const proof = z.object({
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

export async function verifyDevice(
	raw: unknown,
	session: {
		origin: string;
		role: "host" | "viewer";
		target: string;
		nonce: string;
	},
) {
	const claim = proof.parse(raw);
	const bytes = decode(claim.key);
	const key = await crypto.subtle.importKey(
		"raw",
		bytes,
		"Ed25519",
		isExtractable,
		["verify"],
	);
	const input = new TextEncoder().encode(
		"sandwich/registration/v1/" +
			session.origin +
			session.role +
			"/" +
			session.target +
			"/" +
			session.nonce,
	);

	if (
		!(await crypto.subtle.verify(
			"Ed25519",
			key,
			decode(claim.signature),
			input,
		))
	) {
		throw Error();
	}

	const hash = await crypto.subtle.digest("SHA-256", bytes);
	const id = deviceId(hash);

	return { id, proof: claim };
}
