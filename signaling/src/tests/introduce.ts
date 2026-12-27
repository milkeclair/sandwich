import { receive } from "./receive";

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

export async function introduce(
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
