/// <reference types="@cloudflare/vitest-plugin/types" />
import { runInDurableObject } from "cloudflare:test";
import { expect, it } from "vitest";
import { renewalMs } from "./renewal";
import { introduced } from "./tests/introduced";
import { receive } from "./tests/receive";

async function active() {
	const pair = await introduced();
	const { host, ws, signature } = pair;
	const checked = receive(host.ws);
	ws.send(JSON.stringify({ type: "checked", signature }));
	await checked;
	const offer = receive(ws);
	host.ws.send(JSON.stringify({ type: "offer", sdp: "offer", signature }));
	await offer;
	const answer = receive(host.ws);
	ws.send(JSON.stringify({ type: "answer", sdp: "answer", signature }));
	await answer;

	return pair;
}

it("無関係な接続が残っていても共有中の二台の次回確認を予約する", async () => {
	const { host, ws, viewer } = await active();
	try {
		const scheduled = await runInDurableObject(host.room, async (room, ctx) => {
			const extra = new WebSocketPair();
			ctx.acceptWebSocket(extra[1], ["viewer"]);
			extra[0].accept();
			extra[1].serializeAttachment({
				role: "viewer",
				stage: "challenge",
				nonce: "other",
				expires: Date.now() + renewalMs,
			});
			await ctx.storage.deleteAlarm();
			await room.alarm();
			const next = await ctx.storage.getAlarm();
			extra[0].close();

			return next;
		});
		expect(scheduled).not.toBeNull();
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});

it("登録を再確認した両端へ更新を通知する", async () => {
	const { host, ws, viewer } = await active();
	try {
		const first = receive(host.ws);
		const second = receive(ws);
		await runInDurableObject(host.room, (room) => room.alarm());
		expect([
			JSON.parse(await first).type,
			JSON.parse(await second).type,
		]).toEqual(["lease", "lease"]);
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});
