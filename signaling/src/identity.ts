import { z } from "zod";
import { decode } from "./decode";
import { deviceId } from "./deviceId";
import { encoded } from "./encoded";
import { verifySignature } from "./verifySignature";

const nameLimit = 32;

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
	const message = [
		"sandwich/registration/v1",
		session.origin + session.role,
		session.target,
		session.nonce,
	].join("/");

	if (
		!(await verifySignature(bytes, { message, signature: claim.signature }))
	) {
		throw Error();
	}

	const hash = await crypto.subtle.digest("SHA-256", bytes);
	const id = deviceId(hash);

	return { id, proof: claim };
}
