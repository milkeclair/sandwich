/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject, runInDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";
import { migrate } from "./migration";

async function registered(owner: string) {
	const registry = exports.Room.getByName(crypto.randomUUID());
	const key = crypto.randomUUID();
	const generation = crypto.randomUUID().replaceAll("-", "");
	await runInDurableObject(registry, (_room, ctx) => {
		migrate(ctx.storage.sql);
		ctx.storage.sql.exec(
			"INSERT INTO devices(key,owner,id,name,seen,generation) VALUES(?,?,?,'',?,?)",
			key,
			owner,
			"ABCD-EFGH-JKMN",
			Date.now(),
			generation,
		);
	});
	await evictDurableObject(registry);

	return { registry, key, generation };
}

it("台帳に残っていても現在の許可リストにない所有者は共有を継続できない", async () => {
	const { registry, key, generation } = await registered("removed@example.com");
	expect(await registry.active(key, { generation })).toBe(false);
});

it("台帳が休止しても許可リストの2人目の登録を確認できる", async () => {
	const { registry, key, generation } = await registered("test@example.com");
	expect(await registry.active(key, { generation })).toBe(true);
});

it("許可を外した所有者は登録済みでも新しい受付を確定できない", async () => {
	const email = "removed@example.com";
	const { registry, key } = await registered(email);
	const device = { key, id: "ABCD-EFGH-JKMN", name: "PC", seen: Date.now() };
	expect(
		await registry.attach(email, {
			device,
			room: device.id,
			nonce: crypto.randomUUID(),
		}),
	).toBe("revoked");
});

it("利用許可の変更だけでは台帳から登録を削除しない", async () => {
	const { registry, key, generation } = await registered("removed@example.com");
	await registry.active(key, { generation });
	const owner = await runInDurableObject(
		registry,
		(_room, ctx) =>
			ctx.storage.sql.exec("SELECT owner FROM devices WHERE key=?", key).one()
				.owner,
	);
	expect(owner).toBe("removed@example.com");
});
