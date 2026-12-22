import { receive } from "./receive";
import { waiting } from "./waiting";

type Endpoint = { key: string; ws: WebSocket };
async function exchange(
	host: Endpoint,
	{ ws, key, signature }: Endpoint & { signature: string },
) {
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
			key: key,
			signature,
			known: true,
		}),
	);
	await viewerKey;
}

async function introduce(
	ws: WebSocket,
	{
		host,
		viewer,
	}: {
		host: Endpoint & { id: string };
		viewer: {
			key: string;
			answer: (target: string, nonce: string) => Promise<string>;
		};
	},
) {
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
	await exchange(host, { ws, key: viewer.key, signature });

	return signature;
}

export async function introduced() {
	const host = await waiting();
	const viewer = await waiting();
	const response = await host.room.fetch(host.url, { headers: viewer.headers });
	const ws = response.webSocket;

	if (!ws) {
		throw Error("操作側の接続に失敗");
	}

	try {
		const signature = await introduce(ws, { host, viewer });

		return { host, viewer, ws, signature };
	} catch (error) {
		ws.close();
		host.ws.close();
		viewer.ws.close();
		throw error;
	}
}
