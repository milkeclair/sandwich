import { strict as assert } from "node:assert";
import { once } from "node:events";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import { URL } from "node:url";
import { exchangeKeys } from "./exchange.ts";
import { manage } from "./manage.ts";
import { register } from "./register.ts";

const ok = 200;

test("操作側の端末を失効すると接続中の両端に通知する", {
	timeout: 10000,
}, async (context) => {
	const admin = await register(context, { role: "host" });
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	await request;
	await exchangeKeys(host, viewer);
	const offer = JSON.parse(
		await readFile(
			new URL("../../protocol/offer.json", import.meta.url),
			"utf8",
		),
	);
	const received = once(viewer.ws, "message");
	host.ws.send(JSON.stringify(offer));
	await received;
	const answer = once(host.ws, "message");
	viewer.ws.send(JSON.stringify({ ...offer, type: "answer" }));
	await answer;
	const local = once(host.ws, "close");
	const remote = once(viewer.ws, "close");
	assert.equal((await manage(admin, viewer.key)).status, ok);
	assert.deepEqual(
		[(await local)[1].toString(), (await remote)[1].toString()],
		["revoked", "revoked"],
	);
});

test("操作端末の失効を区別できるホストには相手の失効を通知する", {
	timeout: 10000,
}, async (context) => {
	const admin = await register(context, { role: "host" });
	const host = await register(context, {
		role: "host",
		viewerRevocation: true,
	});
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	await request;
	const local = once(host.ws, "close");
	const remote = once(viewer.ws, "close");
	assert.equal((await manage(admin, viewer.key)).status, ok);
	assert.deepEqual(
		[(await local)[1].toString(), (await remote)[1].toString()],
		["viewer_revoked", "revoked"],
	);
});

test("受信端末自身が失効した場合は再受付を促さない", {
	timeout: 10000,
}, async (context) => {
	const admin = await register(context, { role: "host" });
	const host = await register(context, {
		role: "host",
		viewerRevocation: true,
	});
	const request = once(host.ws, "message");
	await register(context, { role: "viewer", target: host.id });
	await request;
	const closed = once(host.ws, "close");
	assert.equal((await manage(admin, host.key)).status, ok);
	assert.equal((await closed)[1].toString(), "revoked");
});
