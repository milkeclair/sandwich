import { strict as assert } from "node:assert";
import { sign } from "node:crypto";
import { once } from "node:events";
import type { TestContext } from "node:test";

import WebSocket from "ws";
import { device } from "./device.ts";
import { manage } from "./manage.ts";

const keyLength = 43;
const ok = 200;

const origin = `http://127.0.0.1:${Number(process.env.PORT)}`;

export async function register(
	context: TestContext,
	{
		role,
		target,
		viewerRevocation,
	}: { role: "host" | "viewer"; target?: string; viewerRevocation?: boolean },
) {
	const { key, privateKey, id } = device();
	assert.equal((await manage({ key, privateKey }, "enroll")).status, ok);
	const route = `${role}/${target ?? id}`;
	const ws = new WebSocket(`${origin.replace("http:", "ws:")}/v2/${route}`, {
		origin,
	});
	context.after(() => ws.terminate());
	const [challenge] = await once(ws, "message");
	const input = Buffer.from(
		"sandwich/registration/v1/" +
			origin +
			"/" +
			route +
			"/" +
			JSON.parse(challenge).nonce,
	);
	const signature = sign(null, input, privateKey).toString("base64url");
	const registered = once(ws, "message");
	ws.send(
		JSON.stringify({
			type: "proof",
			viewerRevocation,
			nonce: crypto.randomUUID(),
			key,
			signature,
			commitment: role === "viewer" ? "A".repeat(keyLength) : undefined,
		}),
	);
	const [message] = await registered;

	return { ws, id, key, privateKey, binding: JSON.parse(message).binding };
}
