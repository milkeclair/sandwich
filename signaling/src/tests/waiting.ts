import { exports } from "cloudflare:workers";
import { closed } from "./closed";
import { credentials } from "./credentials";
import { receive } from "./receive";

const origin = "https://sandwich.example";
const email = "first@example.com";

async function ready(
	ws: WebSocket,
	{ key, id, sign }: Awaited<ReturnType<typeof credentials>>,
) {
	const challenge = receive(ws);
	ws.accept();
	const { nonce } = JSON.parse(await challenge);
	const signature = await sign(
		["sandwich/registration/v1", origin, "host", id, nonce].join("/"),
	);
	const response = Promise.race([receive(ws), closed(ws).then(() => null)]);
	ws.send(
		JSON.stringify({
			type: "proof",
			nonce: crypto.randomUUID(),
			key,
			signature,
			lease: true,
			viewerRevocation: true,
		}),
	);

	const received = await response;

	if (!received || JSON.parse(received).type !== "ready") {
		throw Error("署名を確認できない");
	}

	return nonce;
}

async function register({
	key,
	sign,
}: Pick<Awaited<ReturnType<typeof credentials>>, "key" | "sign">) {
	const registry = exports.Room.getByName("devices");

	const token = await registry.enrollment(email, key);
	const signed = await sign(
		["sandwich/devices", origin, "enroll", token].join("/"),
	);
	const registered = await registry.manage(email, {
		origin,
		input: {
			key,
			nonce: token,
			target: "enroll",
			signature: signed,
		},
	});

	if (!registered) {
		throw Error("登録に失敗");
	}

	return registry;
}

export async function waiting() {
	const client = await credentials();
	const { key, id, sign } = client;
	const room = exports.Room.getByName(`v2:${id}`);
	const headers = {
		Origin: origin,
		Upgrade: "websocket",
		"X-Verified-Email": email,
	};
	const registry = await register(client);

	const response = await room.fetch(`${origin}/v2/host/${id}`, { headers });
	const ws = response.webSocket;

	if (!ws) {
		throw Error("受付を開始できない");
	}

	const nonce = await ready(ws, client);
	async function proof(target: string) {
		const challenge = await registry.challenge(email, key);
		const signature = await sign(
			["sandwich/devices", origin, target, challenge].join("/"),
		);

		return { key, nonce: challenge, target, signature };
	}

	function answer(target: string, challenge: string) {
		return sign(
			["sandwich/registration/v1", origin, "viewer", target, challenge].join(
				"/",
			),
		);
	}

	return {
		room,
		id,
		answer,
		ready: (socket: WebSocket) => ready(socket, client),
		ws,
		key,
		nonce,
		headers,
		proof,
		registry,
		origin,
		email,
		url: `${origin}/v2/viewer/${id}`,
	};
}
