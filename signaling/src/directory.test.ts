/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject } from "cloudflare:test";

import { expect, it } from "vitest";

import { device } from "./tests/device";
import { setup } from "./tests/directory";
import { enroll } from "./tests/enroll";

const origin = "https://sandwich.example";
const owner = "first@example.com";
const other = "test@example.com";
it("別の利用者の端末を一覧に含めない", async () => {
	const { registry, proof, admin, lost } = await setup();
	const guest = await device();
	await enroll(registry, { email: other, client: guest });
	await registry.attach(other, {
		device: guest.entry,
		room: guest.entry.id,
		nonce: crypto.randomUUID(),
	});
	const response = await registry.manage(owner, {
		origin,
		input: await proof("list"),
	});
	expect(response?.devices.map((device) => device.key).sort()).toEqual(
		[admin.entry.key, lost.entry.key].sort(),
	);
});
it("他人の鍵を失効できない", async () => {
	const { registry, proof } = await setup();
	const guest = await device();
	await enroll(registry, { email: other, client: guest });
	const result = await registry.attach(other, {
		device: guest.entry,
		room: guest.entry.id,
		nonce: crypto.randomUUID(),
	});

	if (typeof result === "string") {
		throw Error();
	}

	await registry.manage(owner, {
		origin,
		input: await proof(guest.entry.key + "." + result.generation),
	});
	expect(
		await registry.active(guest.entry.key, { generation: result.generation }),
	).toBe(true);
});
it("署名した相手を入れ替えると失効できない", async () => {
	const { registry, proof, lost } = await setup();
	const request = await proof(lost.entry.key);
	expect(
		await registry.manage(owner, {
			origin,
			input: { ...request, target: "list" },
		}),
	).toBeNull();
});
it("同じ署名を二度利用できない", async () => {
	const { registry, proof } = await setup();
	const request = await proof("list");
	await registry.manage(owner, { origin, input: request });
	expect(await registry.manage(owner, { origin, input: request })).toBeNull();
});
it("失効した鍵が別のアカウントで復活しない", async () => {
	const { registry, proof, lost } = await setup();
	await registry.manage(owner, { origin, input: await proof(lost.entry.key) });
	expect(
		await registry.attach(other, {
			device: lost.entry,
			room: lost.entry.id,
			nonce: crypto.randomUUID(),
		}),
	).toBe("unregistered");
});
it("失効した端末では発行済みの要求も使えない", async () => {
	const { registry, proof, lost } = await setup();
	const req = await lost.sign(
		"list",
		await registry.challenge(owner, lost.entry.key),
	);
	await registry.manage(owner, { origin, input: await proof(lost.entry.key) });
	expect(await registry.manage(owner, { origin, input: req })).toBeNull();
});
it("一覧の休止後にも失効した端末の接続先へ通知する", async () => {
	const { registry, proof, lost, nonce } = await setup();
	await evictDurableObject(registry);
	const result = await registry.manage(owner, {
		origin,
		input: await proof(lost.entry.key),
	});
	expect(result?.rooms).toEqual([{ room: lost.entry.id, nonce }]);
});

it("前の接続の終了が遅れても同じ部屋の新しい通知先を維持する", async () => {
	const { registry, proof, lost } = await setup();
	const room = lost.entry.id;
	const previous = crypto.randomUUID();
	await registry.attach(owner, { device: lost.entry, room, nonce: previous });
	const nonce = crypto.randomUUID();
	await registry.attach(owner, { device: lost.entry, room, nonce });
	await registry.leave(lost.entry.key, { room, nonce: previous });
	const result = await registry.manage(owner, {
		origin,
		input: await proof(lost.entry.key),
	});
	expect(result?.rooms).toEqual([{ room, nonce }]);
});

it("接続を終了した部屋を失効通知の対象から外す", async () => {
	const { registry, proof, lost, nonce } = await setup();
	const otherNonce = crypto.randomUUID();
	await registry.attach(owner, {
		device: lost.entry,
		room: "other",
		nonce: otherNonce,
	});
	await registry.leave(lost.entry.key, { room: "other", nonce: otherNonce });
	const result = await registry.manage(owner, {
		origin,
		input: await proof(lost.entry.key),
	});
	expect(result?.rooms).toEqual([{ room: lost.entry.id, nonce }]);
});

it("同じ端末で複数の部屋に接続したときにすべての部屋へ通知する", async () => {
	const { registry, proof, lost } = await setup();
	await registry.attach(owner, {
		device: lost.entry,
		room: "other",
		nonce: crypto.randomUUID(),
	});
	const result = await registry.manage(owner, {
		origin,
		input: await proof(lost.entry.key),
	});
	expect(result?.rooms.map(({ room }) => room).sort()).toEqual([
		lost.entry.id,
		"other",
	]);
});
