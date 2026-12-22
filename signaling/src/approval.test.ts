/// <reference types="@cloudflare/vitest-plugin/types" />
import { expect, it } from "vitest";
import { receive, waiting } from "./waiting.test-helper";

function closed(ws: WebSocket) {
	return new Promise<string>((resolve) => {
		ws.addEventListener("close", (event) => resolve(event.reason), {
			once: true,
		});
	});
}

it("承認画面を使えない場合は操作側に現地での承認を案内する", async () => {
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
		const stopped = closed(ws);
		host.ws.send(
			JSON.stringify({ type: "reject", reason: "approval_required" }),
		);
		expect(await stopped).toBe("approval_required");
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});

it("照合後にホストの画面を使えないことを操作側に伝える", async () => {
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
		const stopped = closed(ws);
		host.ws.send(
			JSON.stringify({ type: "reject", reason: "screen_unavailable" }),
		);
		expect(await stopped).toBe("screen_unavailable");
	} finally {
		ws.close();
		host.ws.close();
		viewer.ws.close();
	}
});
