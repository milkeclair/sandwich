import { strict as assert } from "node:assert";
import { once } from "node:events";
import type WebSocket from "ws";

const prefixLength = 42;
const signatureLength = 86;

export async function exchangeKeys(
	host: { ws: WebSocket },
	viewer: { ws: WebSocket },
) {
	const first = once(viewer.ws, "message");
	host.ws.send(
		JSON.stringify({
			type: "hostKey",
			key: `${"B".repeat(prefixLength)}A`,
			known: false,
			signature: "A".repeat(signatureLength),
		}),
	);
	assert.equal(JSON.parse((await first)[0]).type, "hostKey");
	const second = once(host.ws, "message");
	viewer.ws.send(
		JSON.stringify({
			type: "viewerKey",
			key: `${"C".repeat(prefixLength)}A`,
			known: false,
			signature: "A".repeat(signatureLength),
		}),
	);
	assert.equal(JSON.parse((await second)[0]).type, "viewerKey");
	const check = once(host.ws, "message");
	viewer.ws.send(
		JSON.stringify({ type: "checked", signature: "A".repeat(signatureLength) }),
	);
	assert.equal(JSON.parse((await check)[0]).type, "checked");
}
