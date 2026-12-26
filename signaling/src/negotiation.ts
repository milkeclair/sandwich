import { z } from "zod";
import { encoded } from "./encoded";

const sdpLimit = 50_000;

export type Stage =
	| "challenge"
	| "waiting"
	| "introduced"
	| "disclosed"
	| "comparing"
	| "pending"
	| "permissions"
	| "offered"
	| "active";
const signature = z.string().regex(/^[A-Za-z0-9_-]{86}$/);
const hostKey = z.object({
	type: z.literal("hostKey"),
	key: encoded,
	signature,
	known: z.boolean(),
});
const viewerKey = z.object({
	type: z.literal("viewerKey"),
	key: encoded,
	signature,
	known: z.boolean(),
});
const checked = z.object({ type: z.literal("checked"), signature });

const permissions = z.strictObject({ type: z.literal("permissions") });
const description = z.object({
	type: z.enum(["offer", "answer"]),
	sdp: z.string().min(1).max(sdpLimit),
	signature,
});

export function advance(
	{ role, stage }: { role: "host" | "viewer"; stage: Stage },
	msg: unknown,
): [Stage, object] {
	if (role === "host" && stage === "introduced") {
		return ["disclosed", hostKey.parse(msg)];
	}

	if (role === "viewer" && stage === "disclosed") {
		return ["comparing", viewerKey.parse(msg)];
	}

	if (role === "viewer" && stage === "comparing") {
		return ["pending", checked.parse(msg)];
	}

	if (role === "host" && stage === "pending") {
		const wait = permissions.safeParse(msg);

		if (wait.success) {
			return ["permissions", wait.data];
		}
	}

	const signal = description.parse(msg);

	if (
		role === "host" &&
		(stage === "pending" || stage === "permissions") &&
		signal.type === "offer"
	) {
		return ["offered", signal];
	}

	if (role === "viewer" && stage === "offered" && signal.type === "answer") {
		return ["active", signal];
	}

	throw Error();
}
