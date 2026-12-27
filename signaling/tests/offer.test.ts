import { strict as assert } from "node:assert";
import { once } from "node:events";
import { readFile } from "node:fs/promises";
import type { TestContext } from "node:test";
import { test } from "node:test";
import { URL } from "node:url";
import WebSocket from "ws";
import { exchangeKeys } from "./exchange.ts";
import { register } from "./register.ts";

const keyLength = 43;
const conflict = 409;

const origin = `http://127.0.0.1:${Number(process.env.PORT)}`;

test("承認要求後のオファーを操作側へそのまま届ける", {
	timeout: 10000,
}, async (context) => {
	const offer = JSON.parse(
		await readFile(
			new URL("../../protocol/offer.json", import.meta.url),
			"utf8",
		),
	);
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	const [message] = await request;
	assert.match(viewer.binding, /^[a-f0-9]{64}$/);
	assert.equal(JSON.parse(message).binding, viewer.binding);
	await exchangeKeys(host, viewer);
	const received = once(viewer.ws, "message");
	host.ws.send(JSON.stringify(offer));
	const [payload] = await received;
	assert.deepEqual(JSON.parse(payload), offer);
});

test("ホストが拒否すると両端に拒否の理由が届く", {
	timeout: 10000,
}, async (context) => {
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	await request;
	await exchangeKeys(host, viewer);
	const local = once(host.ws, "close");
	const remote = once(viewer.ws, "close");
	host.ws.send(JSON.stringify({ type: "reject" }));
	const [, hostReason] = await local;
	const [, viewerReason] = await remote;
	assert.deepEqual(
		[hostReason.toString(), viewerReason.toString()],
		["rejected", "rejected"],
	);
});

test("承認を待つ間は別の操作側を受け付けない", {
	timeout: 10000,
}, async (context) => {
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	await register(context, { role: "viewer", target: host.id });
	await request;
	const other = new WebSocket(
		`${origin.replace("http:", "ws:")}/v2/viewer/${host.id}`,
		{ origin },
	);
	const [, response] = await once(other, "unexpected-response");
	response.destroy();
	assert.equal(response.statusCode, conflict);
});

test("オファーに先行した操作側の応答を拒否する", {
	timeout: 10000,
}, async (context) => {
	const offer = JSON.parse(
		await readFile(
			new URL("../../protocol/offer.json", import.meta.url),
			"utf8",
		),
	);
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	await request;
	await exchangeKeys(host, viewer);
	const closed = once(viewer.ws, "close");
	viewer.ws.send(JSON.stringify({ ...offer, type: "answer" }));
	const [, reason] = await closed;
	assert.equal(reason.toString(), "invalid");
});

async function sendInvalid(context: TestContext, file: string) {
	const payload = await readFile(
		new URL(`../../protocol/fixtures/${file}`, import.meta.url),
		"utf8",
	);
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	await request;
	await exchangeKeys(host, viewer);
	const closed = once(viewer.ws, "close");
	host.ws.send(payload);
	const [, reason] = await closed;

	return reason.toString();
}

test("種別のないオファーを拒否する", { timeout: 10000 }, async (context) => {
	assert.equal(await sendInvalid(context, "missing.json"), "invalid");
});

test("種別が数値のオファーを拒否する", { timeout: 10000 }, async (context) => {
	assert.equal(await sendInvalid(context, "number.json"), "invalid");
});

test("未定義の種別のオファーを拒否する", {
	timeout: 10000,
}, async (context) => {
	assert.equal(await sendInvalid(context, "unknown.json"), "invalid");
});

test("一時鍵の交換前のオファーを拒否する", {
	timeout: 10000,
}, async (context) => {
	const host = await register(context, { role: "host" });
	const request = once(host.ws, "message");
	const viewer = await register(context, { role: "viewer", target: host.id });
	const [payload] = await request;
	assert.equal(JSON.parse(payload).commitment, "A".repeat(keyLength));
	const closed = once(viewer.ws, "close");
	host.ws.send(
		await readFile(
			new URL("../../protocol/offer.json", import.meta.url),
			"utf8",
		),
	);
	const [, reason] = await closed;
	assert.equal(reason.toString(), "invalid");
});
