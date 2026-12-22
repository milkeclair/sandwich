const generationLength = 32;

/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject, runInDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";

const owner = "first@example.com";
const origin = "https://sandwich.example";

function encode(bytes: ArrayBuffer) {
	return btoa(String.fromCharCode(...new Uint8Array(bytes)))
		.replaceAll("+", "-")
		.replaceAll("/", "_")
		.replaceAll("=", "");
}

async function setup() {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const pair = await crypto.subtle.generateKey("Ed25519", true, [
		"sign",
		"verify",
	]);

	if (!("publicKey" in pair)) {
		throw Error();
	}

	const raw = await crypto.subtle.exportKey("raw", pair.publicKey);

	if (!(raw instanceof ArrayBuffer)) {
		throw Error();
	}

	const key = encode(raw);
	const { privateKey } = pair;
	async function sign(target: string) {
		const nonce =
			target !== "enroll" && target !== "enroll-host"
				? await registry.challenge(owner, key)
				: await registry.enrollment(owner, key);
		const bytes = new TextEncoder().encode(
			["sandwich/devices", origin, target, nonce].join("/"),
		);
		const signature = encode(
			await crypto.subtle.sign("Ed25519", privateKey, bytes),
		);

		return { key, target, nonce, signature };
	}

	async function list() {
		const response = await registry.manage(owner, origin, await sign("list"));

		if (!response || response.devices.length !== 1) {
			throw Error("登録した端末が見つからない");
		}

		return response.devices[0];
	}

	return { registry, sign, list };
}

it("受信用の登録は台帳の休止後も識別できる", async () => {
	const { registry, sign, list } = await setup();
	await registry.manage(owner, origin, await sign("enroll-host"));
	await evictDurableObject(registry);
	expect(await list()).toMatchObject({ receiver: true });
});

it("操作側の登録には受信再開を付与しない", async () => {
	const { registry, sign, list } = await setup();
	await registry.manage(owner, origin, await sign("enroll"));
	expect(await list()).toMatchObject({ receiver: false });
});

it("登録目的を操作側から受信用に書き換えると拒否する", async () => {
	const { registry, sign } = await setup();
	const proof = await sign("enroll");
	expect(
		await registry.manage(owner, origin, { ...proof, target: "enroll-host" }),
	).toBeNull();
});

it("受信登録の再送を拒否する", async () => {
	const { registry, sign } = await setup();
	const proof = await sign("enroll-host");

	if (!(await registry.manage(owner, origin, proof))) {
		throw Error("初回の登録に失敗");
	}

	expect(await registry.manage(owner, origin, proof)).toBeNull();
});

it("旧台帳を移行しても既存の所有者に受信再開を付与しない", async () => {
	const { registry, sign, list } = await setup();
	const { key } = await sign("enroll");
	await runInDurableObject(registry, (_room, ctx) => {
		ctx.storage.sql.exec("ALTER TABLE devices DROP COLUMN receiver");
		ctx.storage.sql.exec(
			"INSERT INTO devices(key,owner,id,name,seen,generation) VALUES(?,?,'existing','PC',1,'original')",
			key,
			owner,
		);
	});
	await evictDurableObject(registry);
	expect(await list()).toMatchObject({
		receiver: false,
		generation: "original",
	});
});

it("操作側から受信用に変更しても同じ端末登録を維持する", async () => {
	const { registry, sign, list } = await setup();
	await registry.manage(owner, origin, await sign("enroll"));
	const before = await list();
	await registry.manage(owner, origin, await sign("host." + before.generation));
	expect(await list()).toEqual({ ...before, receiver: true });
});

it("受信登録だけを解除できる", async () => {
	const { registry, sign, list } = await setup();
	await registry.manage(owner, origin, await sign("enroll-host"));
	const before = await list();
	await registry.manage(
		owner,
		origin,
		await sign("viewer." + before.generation),
	);
	expect(await list()).toEqual({ ...before, receiver: false });
});

it("古い世代の受信登録を拒否する", async () => {
	const { registry, sign } = await setup();
	await registry.manage(owner, origin, await sign("enroll"));
	expect(
		await registry.manage(
			owner,
			origin,
			await sign("host." + "0".repeat(generationLength)),
		),
	).toBeNull();
});

it("受信登録の変更要求は再利用できない", async () => {
	const { registry, sign, list } = await setup();
	await registry.manage(owner, origin, await sign("enroll"));
	const generation = (await list()).generation;
	const proof = await sign("host." + generation);

	if (!(await registry.manage(owner, origin, proof))) {
		throw Error();
	}

	await registry.manage(owner, origin, await sign("viewer." + generation));
	expect(await registry.manage(owner, origin, proof)).toBeNull();
});

it("本人確認した所有者が異なる場合は受信登録を拒否する", async () => {
	const { registry, sign, list } = await setup();
	await registry.manage(owner, origin, await sign("enroll"));
	const proof = await sign("host." + (await list()).generation);
	expect(await registry.manage("other@example.com", origin, proof)).toBeNull();
});
