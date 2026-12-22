/// <reference types="@cloudflare/vitest-plugin/types" />
import { runInDurableObject } from "cloudflare:test";
import { exports } from "cloudflare:workers";
import { expect, it } from "vitest";

it("以前の台帳に登録済みの端末でも最初の接続から登録を識別できる", async () => {
	const registry = exports.Room.getByName(crypto.randomUUID());
	await runInDurableObject(registry, (_room, ctx) => {
		ctx.storage.sql.exec(`CREATE TABLE devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, revoked INTEGER DEFAULT 0,
      nonce TEXT, issued INTEGER)`);
		ctx.storage.sql.exec(
			"INSERT INTO devices(key,owner,id,name,seen) VALUES('existing','first@example.com','device','PC',1)",
		);
	});
	const result = await registry.attach("first@example.com", {
		device: { key: "existing", id: "device", seen: 2, name: "PC" },
		room: "device",
		nonce: crypto.randomUUID(),
	});

	if (typeof result === "string") {
		throw Error();
	}

	expect(result.generation).toMatch(/^[0-9a-f]{32}$/);
});

it("旧台帳で失効した端末の行と部屋の鍵を削除する", async () => {
	const registry = exports.Room.getByName("devices");
	const room = exports.Room.getByName("v2:old");
	await runInDurableObject(room, (_room, ctx) =>
		ctx.storage.kv.put("owner", "past"),
	);
	await runInDurableObject(registry, (_room, ctx) => {
		ctx.storage.sql.exec(`CREATE TABLE devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, revoked INTEGER DEFAULT 0,
      nonce TEXT, issued INTEGER)`);
		ctx.storage.sql.exec(
			"INSERT INTO devices(key,owner,id,name,seen,revoked) VALUES('past','owner','old','',0,1)",
		);
	});
	await registry.challenge("owner", "past");
	await runInDurableObject(registry, async (instance, ctx) => {
		await instance.alarm();
		expect(ctx.storage.sql.exec("SELECT key FROM devices").toArray()).toEqual(
			[],
		);
		expect(ctx.storage.sql.exec("SELECT key FROM legacy").toArray()).toEqual(
			[],
		);
	});
	await runInDurableObject(room, (_room, ctx) =>
		expect(ctx.storage.kv.get("owner")).toBeUndefined(),
	);
});

it("旧台帳の片付けと失効通知が同時に残っている場合は両方を処理する", async () => {
	const registry = exports.Room.getByName("devices");
	await registry.challenge("owner", "old");
	await runInDurableObject(registry, async (instance, ctx) => {
		const sql = ctx.storage.sql;
		sql.exec("INSERT INTO legacy VALUES('previous','old')");
		sql.exec("INSERT INTO notices VALUES('current','room','nonce')");
		await instance.alarm();
		expect(
			sql
				.exec("SELECT key FROM legacy UNION ALL SELECT key FROM notices")
				.toArray(),
		).toEqual([]);
		expect(await ctx.storage.getAlarm()).toBeNull();
	});
});
