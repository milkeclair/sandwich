import { strict as assert } from "node:assert";
import { sign } from "node:crypto";

const keyLength = 43;
const ok = 200;

const origin = "http://127.0.0.1:" + Number(process.env.PORT);
async function resolveTarget(owner, target) {
	if (target.length === keyLength) {
		const list = await (await manage(owner, "list")).json();
		const entry = list.devices.find((device) => device.key === target);

		return target + "." + entry.generation;
	}

	return target;
}

export async function manage(owner, action) {
	const target = await resolveTarget(owner, action);
	const url = origin + "/v2/devices";
	const headers = {
		Origin: origin,
		"X-Device-Key": owner.key,
		"Content-Type": "application/json",
	};
	const challenge = await fetch(
		url +
			(target === "enroll" || target === "enroll-host"
				? "/enrollment"
				: "/challenge"),
		{ method: "POST", headers, body: "{}" },
	);
	assert.equal(challenge.status, ok);
	const { nonce } = await challenge.json();
	const bytes = Buffer.from(
		"sandwich/devices/" + origin + "/" + target + "/" + nonce,
	);
	const signature = sign(null, bytes, owner.privateKey).toString("base64url");

	return fetch(url, {
		method: "POST",
		headers,
		body: JSON.stringify({ key: owner.key, target, nonce, signature }),
	});
}
