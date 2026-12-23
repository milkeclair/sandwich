const switchingProtocols = 101;

/// <reference types="@cloudflare/vitest-plugin/types" />
import {
	evictDurableObject,
	runDurableObjectAlarm,
	runInDurableObject,
} from "cloudflare:test";
import { expect, it } from "vitest";
import { directory } from "./directory";
import { closed } from "./tests/closed";
import { waiting } from "./tests/waiting";

it("同じ鍵でも古い接続への失効通知は現在の受付を閉じない", async () => {
	const { room, ws, key, headers, url } = await waiting();
	try {
		await room.disconnect(key, crypto.randomUUID());
		const viewer = await room.fetch(url, { headers });
		viewer.webSocket?.accept();
		viewer.webSocket?.close();
		expect(viewer.status).toBe(switchingProtocols);
	} finally {
		ws.close();
	}
});

it("失効時の接続に一致する受付を終了する", async () => {
	const { room, ws, key, nonce } = await waiting();
	const reason = closed(ws);
	await room.disconnect(key, nonce);
	expect(await reason).toBe("revoked");
	ws.close();
});

it("登録削除直後に通知が中断しても台帳の再起動後に古い受付を閉じる", async () => {
	const admin = await waiting();
	const lost = await waiting();
	const { registry, origin, email, proof } = admin;
	try {
		const list = await registry.manage(email, {
			origin,
			input: await proof("list"),
		});
		const device = list?.devices.find((item) => item.key === lost.key);

		if (!device) {
			throw Error("登録がない");
		}

		const request = await proof(`${lost.key}.${device.generation}`);
		const reason = closed(lost.ws);
		// 失効の確定後、通知処理へ進む前に呼び出し元が終了する。
		await runInDurableObject(registry, async (_room, ctx) => {
			const result = await directory(ctx.storage).manage(email, {
				origin,
				input: request,
			});

			if (!result) {
				throw Error("登録を削除できない");
			}
		});
		await evictDurableObject(registry);

		if (!(await runDurableObjectAlarm(registry))) {
			throw Error("通知を再試行できない");
		}

		expect(await reason).toBe("revoked");
	} finally {
		admin.ws.close();
		lost.ws.close();
	}
});

it("通知が届いたら再試行の予約と一時保存した通知先を破棄する", async () => {
	const admin = await waiting();
	const lost = await waiting();
	const { registry, origin, email, proof } = admin;
	try {
		const list = await registry.manage(email, {
			origin,
			input: await proof("list"),
		});
		const device = list?.devices.find((item) => item.key === lost.key);

		if (!device) {
			throw Error("登録がない");
		}

		const request = await proof(`${lost.key}.${device.generation}`);

		if (!(await registry.manage(email, { origin, input: request }))) {
			throw Error("登録を削除できない");
		}

		await runInDurableObject(registry, async (_room, ctx) => {
			expect(ctx.storage.sql.exec("SELECT * FROM notices").toArray()).toEqual(
				[],
			);
			expect(await ctx.storage.getAlarm()).toBeNull();
		});
	} finally {
		admin.ws.close();
		lost.ws.close();
	}
});
