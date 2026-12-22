import { exports } from "cloudflare:workers";
import { deviceId } from "../deviceId";

function encode(bytes: ArrayBuffer) {
	return btoa(String.fromCharCode(...new Uint8Array(bytes)))
		.replaceAll("+", "-")
		.replaceAll("/", "_")
		.replaceAll("=", "");
}

export function receive(socket: WebSocket) {
	return new Promise<string>((resolve) => {
		socket.addEventListener("message", (event) => resolve(String(event.data)), {
			once: true,
		});
	});
}

export async function waiting() {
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
	const room = exports.Room.getByName("v2:" + id);
	const origin = "https://sandwich.example";
	const headers = {
		Origin: origin,
		Upgrade: "websocket",
		"X-Verified-Email": "first@example.com",
	};

	const registry = exports.Room.getByName("devices");
	const email = headers["X-Verified-Email"];
	const token = await registry.enrollment(email, key);
	const bytes = new TextEncoder().encode(
		"sandwich/devices/" + origin + "/enroll/" + token,
	);
	const signed = encode(
		await crypto.subtle.sign("Ed25519", pair.privateKey, bytes),
	);

	const registered = await registry.manage(email, origin, {
		key,
		nonce: token,
		target: "enroll",
		signature: signed,
	});

	if (!registered) {
		throw Error("登録に失敗");
	}

	const response = await room.fetch(origin + "/v2/host/" + id, { headers });
	const ws = response.webSocket;

	if (!ws) {
		throw Error("受付を開始できない");
	}

	const challenge = receive(ws);
	ws.accept();
	const { nonce } = JSON.parse(await challenge);
	const input = new TextEncoder().encode(
		"sandwich/registration/v1/" + origin + "/host/" + id + "/" + nonce,
	);
	const signature = encode(
		await crypto.subtle.sign("Ed25519", pair.privateKey, input),
	);
	const ready = receive(ws);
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

	if (JSON.parse(await ready).type !== "ready") {
		throw Error("署名を確認できない");
	}

	const proof = async (target: string) => {
		const nonce = await registry.challenge(email, key);
		const bytes = new TextEncoder().encode(
			["sandwich/devices", origin, target, nonce].join("/"),
		);
		const signature = encode(
			await crypto.subtle.sign("Ed25519", pair.privateKey, bytes),
		);

		return { key, nonce, target, signature };
	};

	return {
		room,
		id,
		async answer(target: string, challenge: string) {
			const input = new TextEncoder().encode(
				"sandwich/registration/v1/" +
					origin +
					"/viewer/" +
					target +
					"/" +
					challenge,
			);

			return encode(
				await crypto.subtle.sign("Ed25519", pair.privateKey, input),
			);
		},
		ws,
		key,
		nonce,
		headers,
		proof,
		registry,
		origin,
		email,
		url: origin + "/v2/viewer/" + id,
	};
}
