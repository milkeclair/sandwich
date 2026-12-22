import { z } from "zod";
import { encoded } from "./encoded";
export const action = z
	.object({
		key: encoded,
		target: z.union([
			z.literal("list"),
			z.literal("enroll"),
			z.literal("enroll-host"),
			z.string().regex(/^(host|viewer)\.[a-f0-9]{32}$/),
			z.string().regex(/^[A-Za-z0-9_-]{43}\.[a-f0-9]{32}$/),
		]),
		nonce: z.uuid(),
		signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
	})
	.strict();
