/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";

import { deviceId } from "./deviceId";

const origin = "https://sandwich.example";
const owner = "first@example.com";
const other = "test@example.com";
function encode(bytes: ArrayBuffer) {
	return btoa(String.fromCharCode(...new Uint8Array(bytes)))
		.replaceAll("+", "-")
		.replaceAll("/", "_")
		.replaceAll("=", "");
}

async function device() {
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

	return {
		entry: {
			id: deviceId(await crypto.subtle.digest("SHA-256", raw)),
			name: "PC",
			key,
			seen: Date.now(),
		},
		sign: async (target: string, nonce: string) => {
			const bytes = new TextEncoder().encode(
				`sandwich/devices/${origin}/${target}/${nonce}`,
			);

			return {
				key,
				target,
				nonce,
				signature: encode(
					await crypto.subtle.sign("Ed25519", pair.privateKey, bytes),
				),
			};
		},
	};
}

async function enroll(
	registry: ReturnType<typeof exports.Room.getByName>,
	email: string,
	client: Awaited<ReturnType<typeof device>>,
) {
	const challenge = await registry.enrollment(email, client.entry.key);
	const proof = await client.sign("enroll", challenge);

	if (!(await registry.manage(email, origin, proof))) {
		throw Error("端末登録に失敗");
	}
}

async function setup() {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const admin = await device();
	const lost = await device();
	await enroll(registry, owner, admin);
	await enroll(registry, owner, lost);
	await registry.attach(
		owner,
		admin.entry,
		admin.entry.id,
		crypto.randomUUID(),
	);
	const nonce = crypto.randomUUID();
	const registration = await registry.attach(
		owner,
		lost.entry,
		lost.entry.id,
		nonce,
	);

	if (typeof registration === "string") {
		throw Error();
	}

	const proof = async (target: string) =>
		admin.sign(
			target === lost.entry.key
				? target + "." + registration.generation
				: target,
			await registry.challenge(owner, admin.entry.key),
		);

	return { registry, admin, lost, proof, nonce };
}
it("別の利用者の端末を一覧に含めない", async () => {
	const { registry, proof, admin, lost } = await setup();
	const guest = await device();
	await enroll(registry, other, guest);
	await registry.attach(
		other,
		guest.entry,
		guest.entry.id,
		crypto.randomUUID(),
	);
	const response = await registry.manage(owner, origin, await proof("list"));
	expect(response?.devices.map((device) => device.key).sort()).toEqual(
		[admin.entry.key, lost.entry.key].sort(),
	);
});
it("他人の鍵を失効できない", async () => {
	const { registry, proof } = await setup();
	const guest = await device();
	await enroll(registry, other, guest);
	const result = await registry.attach(
		other,
		guest.entry,
		guest.entry.id,
		crypto.randomUUID(),
	);

	if (typeof result === "string") {
		throw Error();
	}

	await registry.manage(
		owner,
		origin,
		await proof(guest.entry.key + "." + result.generation),
	);
	expect(await registry.active(guest.entry.key, result.generation)).toBe(true);
});
it("署名した相手を入れ替えると失効できない", async () => {
	const { registry, proof, lost } = await setup();
	const request = await proof(lost.entry.key);
	expect(
		await registry.manage(owner, origin, { ...request, target: "list" }),
	).toBeNull();
});
it("同じ署名を二度利用できない", async () => {
	const { registry, proof } = await setup();
	const request = await proof("list");
	await registry.manage(owner, origin, request);
	expect(await registry.manage(owner, origin, request)).toBeNull();
});
it("失効した鍵が別のアカウントで復活しない", async () => {
	const { registry, proof, lost } = await setup();
	await registry.manage(owner, origin, await proof(lost.entry.key));
	expect(
		await registry.attach(
			other,
			lost.entry,
			lost.entry.id,
			crypto.randomUUID(),
		),
	).toBe("unregistered");
});
it("失効した端末では発行済みの要求も使えない", async () => {
	const { registry, proof, lost } = await setup();
	const req = await lost.sign(
		"list",
		await registry.challenge(owner, lost.entry.key),
	);
	await registry.manage(owner, origin, await proof(lost.entry.key));
	expect(await registry.manage(owner, origin, req)).toBeNull();
});
it("一覧の休止後にも失効した端末の接続先へ通知する", async () => {
	const { registry, proof, lost, nonce } = await setup();
	await evictDurableObject(registry);
	const result = await registry.manage(
		owner,
		origin,
		await proof(lost.entry.key),
	);
	expect(result?.rooms).toEqual([{ room: lost.entry.id, nonce }]);
});

it("前の接続の終了が遅れても同じ部屋の新しい通知先を維持する", async () => {
	const { registry, proof, lost } = await setup();
	const room = lost.entry.id;
	const previous = crypto.randomUUID();
	await registry.attach(owner, lost.entry, room, previous);
	const nonce = crypto.randomUUID();
	await registry.attach(owner, lost.entry, room, nonce);
	await registry.leave(lost.entry.key, room, previous);
	const result = await registry.manage(
		owner,
		origin,
		await proof(lost.entry.key),
	);
	expect(result?.rooms).toEqual([{ room, nonce }]);
});

it("接続を終了した部屋を失効通知の対象から外す", async () => {
	const { registry, proof, lost, nonce } = await setup();
	const otherNonce = crypto.randomUUID();
	await registry.attach(owner, lost.entry, "other", otherNonce);
	await registry.leave(lost.entry.key, "other", otherNonce);
	const result = await registry.manage(
		owner,
		origin,
		await proof(lost.entry.key),
	);
	expect(result?.rooms).toEqual([{ room: lost.entry.id, nonce }]);
});

it("同じ端末で複数の部屋に接続したときにすべての部屋へ通知する", async () => {
	const { registry, proof, lost } = await setup();
	await registry.attach(owner, lost.entry, "other", crypto.randomUUID());
	const result = await registry.manage(
		owner,
		origin,
		await proof(lost.entry.key),
	);
	expect(result?.rooms.map(({ room }) => room).sort()).toEqual([
		lost.entry.id,
		"other",
	]);
});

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
	await enroll(registry, owner, lost);
	expect(await registry.active(key, old.generation)).toBe(false);
});
