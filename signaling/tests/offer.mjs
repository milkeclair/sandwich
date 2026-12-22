import { strict as assert } from "node:assert";
import { createHash, generateKeyPairSync, sign } from "node:crypto";
import { once } from "node:events";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import WebSocket from "ws";
import { formatId } from "./device-id.js";
import { manage } from "./manage.js";

const keyLength = 43;
const prefixLength = 42;
const signatureLength = 86;
const ok = 200;
const conflict = 409;

const origin = "http://127.0.0.1:" + Number(process.env.PORT);

async function register(t, role, target, viewerRevocation) {
	const { publicKey, privateKey } = generateKeyPairSync("ed25519");
	const key = publicKey.export({ format: "jwk" }).x;
	const hash = createHash("sha256")
		.update(Buffer.from(key, "base64url"))
		.digest();
	const id = formatId(hash);
	assert.equal((await manage({ key, privateKey }, "enroll")).status, ok);
	const route = role + "/" + (target ?? id);
	const ws = new WebSocket(origin.replace("http:", "ws:") + "/v2/" + route, {
		origin,
	});
	t.after(() => ws.terminate());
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

async function exchangeKeys(host, viewer) {
	const first = once(viewer.ws, "message");
	host.ws.send(
		JSON.stringify({
			type: "hostKey",
			key: "B".repeat(prefixLength) + "A",
			known: false,
			signature: "A".repeat(signatureLength),
		}),
	);
	assert.equal(JSON.parse((await first)[0]).type, "hostKey");
	const second = once(host.ws, "message");
	viewer.ws.send(
		JSON.stringify({
			type: "viewerKey",
			key: "C".repeat(prefixLength) + "A",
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

test("承認要求後のオファーを操作側へそのまま届ける", {
	timeout: 10000,
}, async (t) => {
	const offer = JSON.parse(
		await readFile(
			new URL("../../protocol/offer.json", import.meta.url),
			"utf8",
		),
	);
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
	const [message] = await request;
	assert.match(viewer.binding, /^[a-f0-9]{64}$/);
	assert.equal(JSON.parse(message).binding, viewer.binding);
	await exchangeKeys(host, viewer);
	const received = once(viewer.ws, "message");
	host.ws.send(JSON.stringify(offer));
	const [data] = await received;
	assert.deepEqual(JSON.parse(data), offer);
});

test("ホストが拒否すると両端に拒否の理由が届く", {
	timeout: 10000,
}, async (t) => {
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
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
}, async (t) => {
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	await register(t, "viewer", host.id);
	await request;
	const other = new WebSocket(
		origin.replace("http:", "ws:") + "/v2/viewer/" + host.id,
		{ origin },
	);
	const [, response] = await once(other, "unexpected-response");
	response.destroy();
	assert.equal(response.statusCode, conflict);
});

test("オファーに先行した操作側の応答を拒否する", {
	timeout: 10000,
}, async (t) => {
	const offer = JSON.parse(
		await readFile(
			new URL("../../protocol/offer.json", import.meta.url),
			"utf8",
		),
	);
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
	await request;
	await exchangeKeys(host, viewer);
	const closed = once(viewer.ws, "close");
	viewer.ws.send(JSON.stringify({ ...offer, type: "answer" }));
	const [, reason] = await closed;
	assert.equal(reason.toString(), "invalid");
});

async function sendInvalid(t, file) {
	const data = await readFile(
		new URL("../../protocol/fixtures/" + file, import.meta.url),
		"utf8",
	);
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
	await request;
	await exchangeKeys(host, viewer);
	const closed = once(viewer.ws, "close");
	host.ws.send(data);
	const [, reason] = await closed;

	return reason.toString();
}

test("種別のないオファーを拒否する", { timeout: 10000 }, async (t) => {
	assert.equal(await sendInvalid(t, "missing.json"), "invalid");
});

test("種別が数値のオファーを拒否する", { timeout: 10000 }, async (t) => {
	assert.equal(await sendInvalid(t, "number.json"), "invalid");
});

test("未定義の種別のオファーを拒否する", { timeout: 10000 }, async (t) => {
	assert.equal(await sendInvalid(t, "unknown.json"), "invalid");
});

test("一時鍵の交換前のオファーを拒否する", { timeout: 10000 }, async (t) => {
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
	const [data] = await request;
	assert.equal(JSON.parse(data).commitment, "A".repeat(keyLength));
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

test("操作側の端末を失効すると接続中の両端に通知する", {
	timeout: 10000,
}, async (t) => {
	const admin = await register(t, "host");
	const host = await register(t, "host");
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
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
}, async (t) => {
	const admin = await register(t, "host");
	const host = await register(t, "host", undefined, true);
	const request = once(host.ws, "message");
	const viewer = await register(t, "viewer", host.id);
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
}, async (t) => {
	const admin = await register(t, "host");
	const host = await register(t, "host", undefined, true);
	const request = once(host.ws, "message");
	await register(t, "viewer", host.id);
	await request;
	const closed = once(host.ws, "close");
	assert.equal((await manage(admin, host.key)).status, ok);
	assert.equal((await closed)[1].toString(), "revoked");
});
