import { exports } from "cloudflare:workers";
import { deviceId } from "./deviceId";
import { receive } from "./waiting.test-helper";

function encode(bytes: ArrayBuffer) {
	return btoa(String.fromCharCode(...new Uint8Array(bytes)))
		.replaceAll("+", "-")
		.replaceAll("/", "_")
		.replaceAll("=", "");
}

export async function receiver(
	enroll = "enroll-host",
	owner = "first@example.com",
) {
	const pair = await crypto.subtle.generateKey("Ed25519", true, [
		"sign",
		"verify",
	]);

	if (!("publicKey" in pair)) {
		throw Error();
	}

	const raw = await crypto.subtle.exportKey("raw", pair.publicKey);

	if (!(raw instanceof ArrayBuffer)) {
		throw Error();
	}

	const key = encode(raw);
	const id = deviceId(await crypto.subtle.digest("SHA-256", raw));
	const registry = exports.Room.getByName("devices");
	const room = exports.Room.getByName("v2:" + id);
	const origin = "https://sandwich.example";

	const url = origin + "/v2/resume";
	const headers = {
		Origin: origin,
		"X-Device-Key": key,
		"CF-Connecting-IP": "192.0.2.1",
	};
	const { privateKey } = pair;

	async function sign(message: string) {
		return encode(
			await crypto.subtle.sign(
				"Ed25519",
				privateKey,
				new TextEncoder().encode(message),
			),
		);
	}

	async function manage(target: string) {
		const nonce = target.startsWith("enroll")
			? await registry.enrollment(owner, key)
			: await registry.challenge(owner, key);
		const signature = await sign(
			["sandwich/devices", origin, target, nonce].join("/"),
		);
		const result = await registry.manage(owner, origin, {
			key,
			nonce,
			target,
			signature,
		});

		if (!result) {
			throw Error("台帳の変更に失敗");
		}

		return result.devices;
	}

	if (enroll) {
		await manage(enroll);
	}

	async function change(role: string) {
		const device = (await manage("list")).find((entry) => entry.key === key);

		if (!device) {
			throw Error("登録がない");
		}

		await manage(role + "." + device.generation);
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

	async function confirm(ws: WebSocket) {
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

	return {
		proof,
		connect,
		registry,
		key,
		room,
		confirm,
		change,
		manage,
		origin,
		id,
	};
}
