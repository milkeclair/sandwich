import { encoded } from "./encoded";
import type { Room } from "./index";

const bodyLimit = 1_024;

export async function management(
	request: Request,
	{ email, rooms }: { email: string; rooms: DurableObjectNamespace<Room> },
) {
	const url = new URL(request.url);
	const key = encoded.safeParse(request.headers.get("X-Device-Key"));

	if (
		request.method !== "POST" ||
		!key.success ||
		request.headers.get("Origin") !== url.origin ||
		request.headers.get("Content-Type") !== "application/json" ||
		Number(request.headers.get("Content-Length") ?? Infinity) > bodyLimit
	) {
		return new Response(null, { status: 400 });
	}

	const registry = rooms.getByName("devices");
	const headers = { "Cache-Control": "no-store" };

	if (url.pathname === "/v2/devices/enrollment") {
		return Response.json(
			{ nonce: await registry.enrollment(email, key.data) },
			{ headers },
		);
	}

	if (url.pathname === "/v2/devices/challenge") {
		return Response.json(
			{ nonce: await registry.challenge(email, key.data) },
			{ headers },
		);
	}

	const payload = await request.json<{ key?: string }>().catch(() => null);

	if (payload?.key !== key.data) {
		return new Response(null, { status: 400 });
	}

	const result = await registry.manage(email, {
		origin: url.origin,
		input: payload,
	});

	if (!result) {
		return new Response(null, { status: 403 });
	}

	return Response.json({ devices: result.devices }, { headers });
}
