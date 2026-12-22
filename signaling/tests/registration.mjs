import { strict as assert } from "node:assert";
import { createHash, generateKeyPairSync, sign } from "node:crypto";
import { once } from "node:events";
import { test } from "node:test";
import WebSocket from "ws";
import { formatId } from "./device-id.js";
import { manage } from "./manage.js";

const ok = 200;
const notFound = 404;
const forbidden = 403;

const origin = "http://127.0.0.1:" + Number(process.env.PORT);
function device() {
	const { publicKey, privateKey } = generateKeyPairSync("ed25519");
	const key = publicKey.export({ format: "jwk" }).x;
	const digest = createHash("sha256")
		.update(Buffer.from(key, "base64url"))
		.digest();

	return { key, privateKey, id: formatId(digest) };
}

async function connect(t, owner) {
	const ws = new WebSocket(
		origin.replace("http:", "ws:") + "/v2/host/" + owner.id,
		{ origin },
	);
	t.after(() => ws.terminate());
	const [message] = await once(ws, "message");
	const { nonce, lease } = JSON.parse(message);
	const input = Buffer.from(
		"sandwich/registration/v1/" + origin + "/host/" + owner.id + "/" + nonce,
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
test("端末の署名を求める時点で登録確認の通知に対応していると伝える", async (t) => {
	const { lease } = await connect(t, device());
	assert.equal(lease, true);
});
test("署名が正しい所有者だけが待機できる", async (t) => {
	const owner = device();
	assert.equal((await manage(owner, "enroll")).status, ok);
	const { ws, proof } = await connect(t, owner);
	ws.send(proof);
	const [msg] = await once(ws, "message");
	assert.equal(JSON.parse(msg).type, "ready");
});
test("異なる要求の署名を拒否する", async (t) => {
	const first = await connect(t, device());
	const second = await connect(t, device());
	second.ws.send(first.proof);
	const [, reason] = await once(second.ws, "close");
	assert.equal(reason.toString(), "invalid");
});
test("署名確認前の接続情報を受け付けない", async (t) => {
	const { ws } = await connect(t, device());
	ws.send(JSON.stringify({ type: "offer", sdp: "test" }));
	const [, reason] = await once(ws, "close");
	assert.equal(reason.toString(), "invalid");
});

test("端末署名のない旧経路を受け付けない", async () => {
	const ws = new WebSocket(origin.replace("http:", "ws:") + "/host/123456789", {
		origin,
	});
	const [, res] = await once(ws, "unexpected-response");
	res.destroy();
	assert.equal(res.statusCode, notFound);
});
test("端末名の制御文字を拒否する", async (t) => {
	const { ws, proof } = await connect(t, device());
	ws.send(JSON.stringify({ ...JSON.parse(proof), name: "invalid\nname" }));
	const [, reason] = await once(ws, "close");
	assert.equal(reason.toString(), "invalid");
});

async function register(t, owner, purpose = "enroll") {
	assert.equal((await manage(owner, purpose)).status, ok);
	const { ws, proof } = await connect(t, owner);
	ws.send(proof);
	const [msg] = await once(ws, "message");
	assert.equal(JSON.parse(msg).type, "ready");

	return ws;
}
test("同じ所有者が失効させた端末の受付を閉じて自動再登録を拒否する", {
	timeout: 8000,
}, async (t) => {
	const admin = device();
	await register(t, admin);
	const lost = device();
	const ws = await register(t, lost, "enroll-host");
	const list = await (await manage(admin, "list")).json();
	assert.equal(
		list.devices.find((item) => item.key === lost.key)?.receiver,
		true,
	);
	const closed = once(ws, "close");
	assert.equal((await manage(admin, lost.key)).status, ok);
	assert.equal((await closed)[1].toString(), "revoked");
	const retry = await connect(t, lost);
	retry.ws.send(retry.proof);
	assert.equal((await once(retry.ws, "close"))[1].toString(), "unregistered");
	await register(t, lost);
	const old = list.devices.find((item) => item.key === lost.key);
	assert.equal(
		(await manage(admin, lost.key + "." + old.generation)).status,
		forbidden,
	);
	const current = await (await manage(lost, "list")).json();
	assert.equal(
		current.devices.find((item) => item.key === lost.key)?.receiver,
		false,
	);
});

test("通常の受付では初回登録されない", { timeout: 5000 }, async (t) => {
	const { ws, proof } = await connect(t, device());
	const closed = once(ws, "close");
	ws.send(proof);
	assert.equal((await closed)[1].toString(), "unregistered");
});

test("以前の署名形式で登録識別子の照合を省略できない", {
	timeout: 5000,
}, async (t) => {
	const owner = device();
	assert.equal((await manage(owner, "enroll")).status, ok);
	const route = "/host/" + owner.id;
	const ws = new WebSocket(origin.replace("http:", "ws:") + "/v2" + route, {
		origin,
	});
	t.after(() => ws.terminate());
	const [challenge] = await once(ws, "message");
	const input = Buffer.from(
		"sandwich/v2/" + origin + route + "/" + JSON.parse(challenge).nonce,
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
