import { strict as assert } from "node:assert";
import { sign } from "node:crypto";
import { once } from "node:events";
import type { TestContext } from "node:test";
import { test } from "node:test";
import WebSocket from "ws";
import { device } from "./device.ts";
import { devices } from "./devices.ts";
import { manage } from "./manage.ts";

const ok = 200;
const notFound = 404;
const forbidden = 403;

const origin = `http://127.0.0.1:${Number(process.env.PORT)}`;
async function connect(context: TestContext, owner: ReturnType<typeof device>) {
	const ws = new WebSocket(
		`${origin.replace("http:", "ws:")}/v2/host/${owner.id}`,
		{ origin },
	);
	context.after(() => ws.terminate());
	const [message] = await once(ws, "message");
	const { nonce, lease } = JSON.parse(message);
	const input = Buffer.from(
		`sandwich/registration/v1/${origin}/host/${owner.id}/${nonce}`,
	);
	const signature = sign(null, input, owner.privateKey).toString("base64url");

	return {
		ws,
		lease,
		proof: JSON.stringify({
			type: "proof",
			nonce: crypto.randomUUID(),
			key: owner.key,
			signature,
		}),
	};
}
test("端末の署名を求める時点で登録確認の通知に対応していると伝える", async (context) => {
	const { lease } = await connect(context, device());
	assert.ok(lease === true);
});
test("署名が正しい所有者だけが待機できる", async (context) => {
	const owner = device();
	assert.equal((await manage(owner, "enroll")).status, ok);
	const { ws, proof } = await connect(context, owner);
	ws.send(proof);
	const [msg] = await once(ws, "message");
	assert.equal(JSON.parse(msg).type, "ready");
});
test("異なる要求の署名を拒否する", async (context) => {
	const first = await connect(context, device());
	const second = await connect(context, device());
	second.ws.send(first.proof);
	const [, reason] = await once(second.ws, "close");
	assert.equal(reason.toString(), "invalid");
});
test("署名確認前の接続情報を受け付けない", async (context) => {
	const { ws } = await connect(context, device());
	ws.send(JSON.stringify({ type: "offer", sdp: "test" }));
	const [, reason] = await once(ws, "close");
	assert.equal(reason.toString(), "invalid");
});

test("端末署名のない旧経路を受け付けない", async () => {
	const ws = new WebSocket(`${origin.replace("http:", "ws:")}/host/123456789`, {
		origin,
	});
	const [, response] = await once(ws, "unexpected-response");
	response.destroy();
	assert.equal(response.statusCode, notFound);
});
test("端末名の制御文字を拒否する", async (context) => {
	const { ws, proof } = await connect(context, device());
	ws.send(JSON.stringify({ ...JSON.parse(proof), name: "invalid\nname" }));
	const [, reason] = await once(ws, "close");
	assert.equal(reason.toString(), "invalid");
});

async function register(
	context: TestContext,
	{
		owner,
		purpose = "enroll",
	}: { owner: ReturnType<typeof device>; purpose?: string },
) {
	assert.equal((await manage(owner, purpose)).status, ok);
	const { ws, proof } = await connect(context, owner);
	ws.send(proof);
	const [msg] = await once(ws, "message");
	assert.equal(JSON.parse(msg).type, "ready");

	return ws;
}
test("同じ所有者が失効させた端末の受付を閉じて自動再登録を拒否する", {
	timeout: 8000,
}, async (context) => {
	const admin = device();
	await register(context, { owner: admin });
	const lost = device();
	const ws = await register(context, { owner: lost, purpose: "enroll-host" });
	const list = devices.parse(await (await manage(admin, "list")).json());
	assert.ok(
		list.devices.find((item) => item.key === lost.key)?.receiver === true,
	);
	const closed = once(ws, "close");
	assert.equal((await manage(admin, lost.key)).status, ok);
	assert.equal((await closed)[1].toString(), "revoked");
	const retry = await connect(context, lost);
	retry.ws.send(retry.proof);
	assert.equal((await once(retry.ws, "close"))[1].toString(), "unregistered");
	await register(context, { owner: lost });
	const old = list.devices.find((item) => item.key === lost.key);
	assert.ok(old);
	assert.equal(
		(await manage(admin, `${lost.key}.${old.generation}`)).status,
		forbidden,
	);
	const current = devices.parse(await (await manage(lost, "list")).json());
	assert.ok(
		current.devices.find((item) => item.key === lost.key)?.receiver === false,
	);
});

test("通常の受付では初回登録されない", { timeout: 5000 }, async (context) => {
	const { ws, proof } = await connect(context, device());
	const closed = once(ws, "close");
	ws.send(proof);
	assert.equal((await closed)[1].toString(), "unregistered");
});

test("以前の署名形式で登録識別子の照合を省略できない", {
	timeout: 5000,
}, async (context) => {
	const owner = device();
	assert.equal((await manage(owner, "enroll")).status, ok);
	const route = `/host/${owner.id}`;
	const ws = new WebSocket(`${origin.replace("http:", "ws:")}/v2${route}`, {
		origin,
	});
	context.after(() => ws.terminate());
	const [challenge] = await once(ws, "message");
	const input = Buffer.from(
		`sandwich/v2/${origin}${route}/${JSON.parse(challenge).nonce}`,
	);
	const signature = sign(null, input, owner.privateKey).toString("base64url");
	const closed = once(ws, "close");
	ws.send(
		JSON.stringify({
			type: "proof",
			nonce: crypto.randomUUID(),
			key: owner.key,
			signature,
		}),
	);
	assert.equal((await closed)[1].toString(), "invalid");
});
