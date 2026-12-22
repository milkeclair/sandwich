import { exports } from "cloudflare:workers";
import { credentials } from "./credentials";
import { receive } from "./receive";

const origin = "https://sandwich.example";
function directory(
	owner: string,
	{ key, sign }: Pick<Awaited<ReturnType<typeof credentials>>, "key" | "sign">,
) {
	const registry = exports.Room.getByName("devices");
	async function manage(target: string) {
		const nonce = target.startsWith("enroll")
			? await registry.enrollment(owner, key)
			: await registry.challenge(owner, key);
		const signature = await sign(
			["sandwich/devices", origin, target, nonce].join("/"),
		);
		const result = await registry.manage(owner, {
			origin,
			input: {
				key,
				nonce,
				target,
				signature,
			},
		});

		if (!result) {
			throw Error("台帳の変更に失敗");
		}

		return result.devices;
	}

	async function change(role: string) {
		const device = (await manage("list")).find((entry) => entry.key === key);

		if (!device) {
			throw Error("登録がない");
		}

		await manage(role + "." + device.generation);
	}

	return { registry, change, manage };
}

async function confirm(
	ws: WebSocket,
	{ id, key, sign }: Awaited<ReturnType<typeof credentials>>,
) {
	const challenge = receive(ws);
	ws.accept();
	const { nonce } = JSON.parse(await challenge);
	const signature = await sign(
		["sandwich/registration/v1", origin, "host", id, nonce].join("/"),
	);
	const ready = receive(ws);
	ws.send(
		JSON.stringify({
			type: "proof",
			signature,
			key,
			nonce: crypto.randomUUID(),
			lease: true,
		}),
	);

	return { ready };
}

export async function receiver(
	enroll = "enroll-host",
	owner = "first@example.com",
) {
	const client = await credentials();
	const { key, id, sign } = client;
	const room = exports.Room.getByName("v2:" + id);

	const url = origin + "/v2/resume";
	const headers = {
		Origin: origin,
		"X-Device-Key": key,
		"CF-Connecting-IP": "192.0.2.1",
	};
	const { registry, manage, change } = directory(owner, client);

	if (enroll) {
		await manage(enroll);
	}

	async function proof(target = id) {
		const response = await exports.default.fetch(url, {
			method: "POST",
			headers,
		});

		if (!response.ok) {
			throw Error("要求発行に失敗 " + response.status);
		}

		const { nonce } = await response.json<{ nonce: string }>();

		return {
			...headers,
			Upgrade: "websocket",
			"X-Device-Nonce": nonce,
			"X-Device-Signature": await sign(
				["sandwich/resume/v1", origin, target, nonce].join("/"),
			),
		};
	}

	function connect(requestHeaders: HeadersInit) {
		return exports.default.fetch(url, { headers: requestHeaders });
	}

	return {
		proof,
		connect,
		registry,
		key,
		room,
		confirm: (ws: WebSocket) => confirm(ws, client),
		change,
		manage,
		origin,
		id,
	};
}
