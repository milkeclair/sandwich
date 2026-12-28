import { encoded } from "./encoded";
import type { Room } from "./index";
import { roomRoute } from "./roomRoute";

export async function resume(
	request: Request,
	{
		rooms,
		attempts,
		revision,
	}: {
		rooms: DurableObjectNamespace<Room>;
		attempts: RateLimit;
		revision: string;
	},
) {
	const url = new URL(request.url);
	const headers = request.headers;

	if (request.method === "GET" && !headers.has("Upgrade") && !url.search) {
		return version(revision);
	}

	const key = encoded.safeParse(headers.get("X-Device-Key"));
	const ip = headers.get("CF-Connecting-IP");

	if (
		!ip ||
		!key.success ||
		(url.search &&
			!(request.method === "GET" && url.search === "?handoff=1")) ||
		headers.get("Origin") !== url.origin ||
		(request.body && headers.get("Content-Length") !== "0")
	) {
		return new Response(null, { status: 400 });
	}

	const limit = await attempts.limit({ key: `resume:${ip}` });

	if (!limit.success) {
		return new Response(null, { status: 429 });
	}

	const registry = rooms.getByName("devices");

	if (request.method === "POST" && !headers.has("Upgrade")) {
		const nonce = await registry.issue(key.data);

		if (!nonce) {
			return new Response(null, { status: 429 });
		}

		return Response.json(
			{ nonce },
			{ headers: { "Cache-Control": "no-store" } },
		);
	}

	if (
		request.method !== "GET" ||
		headers.get("Upgrade")?.toLowerCase() !== "websocket"
	) {
		return new Response(null, { status: 400 });
	}

	return open(rooms, {
		origin: url.origin,
		key: key.data,
		headers,
		handoff: url.search !== "",
	});
}

async function open(
	rooms: DurableObjectNamespace<Room>,
	{
		origin,
		key,
		headers,
		handoff,
	}: { origin: string; key: string; headers: Headers; handoff: boolean },
) {
	const registry = rooms.getByName("devices");
	const device = await registry.redeem(origin, {
		key,
		nonce: headers.get("X-Device-Nonce"),
		signature: headers.get("X-Device-Signature"),
	});

	if (!device) {
		return new Response(null, { status: 403 });
	}

	const route = roomRoute({ target: device.id, handoff });
	const room = rooms.getByName(`v2:${route}`);
	const search = handoff ? "?handoff=1" : "";

	return room.fetch(`${origin}/v2/host/${device.id}${search}`, {
		headers: {
			Upgrade: "websocket",
			"X-Verified-Email": device.owner,
			"X-Receiver-Permission": device.permission,
			"X-Receiver-Key": device.key,
		},
	});
}

function version(revision: string) {
	return new Response(null, {
		status: 400,
		headers: {
			"Cache-Control": "no-store",
			"Sandwich-Resume": "v1",
			"Sandwich-Revision": revision,
		},
	});
}
