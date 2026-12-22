/// <reference types="@cloudflare/vitest-plugin/types" />
import { runDurableObjectAlarm, runInDurableObject } from "cloudflare:test";
import { expect, it } from "vitest";
import { receive, waiting } from "./waiting.test-helper";

function closed(ws: WebSocket) {
	return new Promise<string>((resolve) => {
		ws.addEventListener("close", (event) => resolve(event.reason), {
			once: true,
		});
	});
}

it("共有中に操作側の所有者が許可対象から外れると次の確認で共有を止める", async () => {
	const host = await waiting();
	const viewer = await waiting();
	const response = await host.room.fetch(host.url, { headers: viewer.headers });
	const ws = response.webSocket;

	if (!ws) {
		throw Error("操作側の接続に失敗");
	}

	try {
		const challenge = receive(ws);
		ws.accept();
		const { nonce } = JSON.parse(await challenge);
		const signature = await viewer.answer(host.id, nonce);
		const request = receive(host.ws);
		const owner = receive(ws);
		ws.send(
			JSON.stringify({
				type: "proof",
				nonce: crypto.randomUUID(),
				key: viewer.key,
				signature,
				commitment: viewer.key,
				lease: true,
			}),
		);
		await Promise.all([request, owner]);
		const hostKey = receive(ws);
		host.ws.send(
			JSON.stringify({
				type: "hostKey",
				key: host.key,
				signature,
				known: true,
			}),
		);
		await hostKey;
		const viewerKey = receive(host.ws);
		ws.send(
			JSON.stringify({
				type: "viewerKey",
				key: viewer.key,
				signature,
				known: true,
			}),
		);
		await viewerKey;
		const checked = receive(host.ws);
		ws.send(JSON.stringify({ type: "checked", signature }));
		await checked;
		const offer = receive(ws);
		host.ws.send(JSON.stringify({ type: "offer", sdp: "offer", signature }));
		await offer;
		const answer = receive(host.ws);
		ws.send(JSON.stringify({ type: "answer", sdp: "answer", signature }));
		await answer;
		const stopped = closed(host.ws);
		// Workerの設定はテスト中に変更できないため、対象の行だけを許可リスト外の所有者にする。
		await runInDurableObject(host.registry, (_room, ctx) => {
			ctx.storage.sql.exec(
				"UPDATE devices SET owner='removed@example.com' WHERE key=?",
				viewer.key,
			);
		});

		if (!(await runDurableObjectAlarm(host.room))) {
			throw Error("定期確認の予約がない");
		}

		expect(await stopped).toBe("viewer_revoked");
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});

it("待機中にホストが許可対象から外れた場合は操作側に再試行を促さない", async () => {
	const host = await waiting();
	const viewer = await waiting();
	const response = await host.room.fetch(host.url, { headers: viewer.headers });
	const ws = response.webSocket;

	if (!ws) {
		throw Error("操作側の接続に失敗");
	}

	try {
		await runInDurableObject(host.registry, (_room, ctx) => {
			ctx.storage.sql.exec(
				"UPDATE devices SET owner='removed@example.com' WHERE key=?",
				host.key,
			);
		});
		const challenge = receive(ws);
		ws.accept();
		const { nonce } = JSON.parse(await challenge);
		const signature = await viewer.answer(host.id, nonce);
		const stopped = closed(ws);
		ws.send(
			JSON.stringify({
				type: "proof",
				nonce: crypto.randomUUID(),
				key: viewer.key,
				signature,
				commitment: viewer.key,
			}),
		);
		expect(await stopped).toBe("denied");
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});
