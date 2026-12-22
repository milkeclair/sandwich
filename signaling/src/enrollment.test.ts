/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";

import { device } from "./tests/device";
import { setup } from "./tests/directory";
import { enroll } from "./tests/enroll";

const origin = "https://sandwich.example";
const owner = "first@example.com";
const other = "test@example.com";
it("通常接続の署名確認だけでは未登録端末を台帳に追加しない", async () => {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const guest = await device();
	expect(
		await registry.attach(
			owner,
			guest.entry,
			guest.entry.id,
			crypto.randomUUID(),
		),
	).toBe("unregistered");
});

it("別の所有者の登録要求を流用できない", async () => {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const client = await device();
	const nonce = await registry.enrollment(owner, client.entry.key);
	expect(
		await registry.manage(other, origin, await client.sign("enroll", nonce)),
	).toBeNull();
});
it("登録の署名を端末一覧の取得に流用できない", async () => {
	const { registry, admin } = await setup();
	const nonce = await registry.enrollment(owner, admin.entry.key);
	const request = await admin.sign("enroll", nonce);
	expect(
		await registry.manage(owner, origin, { ...request, target: "list" }),
	).toBeNull();
});
it("使用済みの登録要求は拒否する", async () => {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const client = await device();
	const nonce = await registry.enrollment(owner, client.entry.key);
	const req = await client.sign("enroll", nonce);

	if (!(await registry.manage(owner, origin, req))) {
		throw Error("初回の登録に失敗");
	}

	expect(await registry.manage(owner, origin, req)).toBeNull();
});

it("台帳の休止と再接続を挟んでも同じ登録を使う", async () => {
	const { registry, lost } = await setup();
	const first = await registry.attach(
		owner,
		lost.entry,
		lost.entry.id,
		crypto.randomUUID(),
	);

	if (typeof first === "string") {
		throw Error();
	}

	await evictDurableObject(registry);
	expect(
		await registry.attach(
			owner,
			lost.entry,
			lost.entry.id,
			crypto.randomUUID(),
		),
	).toEqual(first);
});

it("端末鍵が一致しても別の登録では接続を継続できない", async () => {
	const { registry, admin, lost } = await setup();
	const result = await registry.attach(
		owner,
		admin.entry,
		admin.entry.id,
		crypto.randomUUID(),
	);

	if (typeof result === "string") {
		throw Error();
	}

	expect(await registry.active(lost.entry.key, result.generation)).toBe(false);
});

it("同じ鍵を新規登録しても古い登録に対する確認は通らない", async () => {
	const { registry, lost, proof } = await setup();
	const { key, id } = lost.entry;
	const old = await registry.attach(owner, lost.entry, id, crypto.randomUUID());

	if (typeof old === "string") {
		throw Error();
	}

	await registry.manage(owner, origin, await proof(key));
	await enroll(registry, { email: owner, client: lost });
	expect(await registry.active(key, old.generation)).toBe(false);
});
