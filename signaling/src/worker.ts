import type { RateLimit } from "@cloudflare/workers-types";
import { allowed } from "./access";
import type { Room } from "./index";
import { management } from "./management";
import { resume } from "./resume";
import { roomRoute } from "./roomRoute";
import { download } from "./updates";

export type Env = Record<"EMAIL", string> &
	Record<"ATTEMPTS", RateLimit> &
	Record<"ROOMS", DurableObjectNamespace<Room>> &
	Partial<Record<"UPDATES", Fetcher>>;

function root(url: URL) {
	return new Response("sandwich", {
		headers: {
			"Content-Type": "text/plain;charset=utf-8",
			"Cache-Control": "no-store",
			"Content-Security-Policy":
				"default-src 'none'; connect-src 'self' " +
				url.origin.replace(/^http/, "ws") +
				"; style-src 'unsafe-inline'; media-src blob:; frame-ancestors 'none'; base-uri 'none'",
			"Permissions-Policy": "camera=(), microphone=(), display-capture=(self)",
			"Referrer-Policy": "no-referrer",
		},
	});
}

const actions = new Set([
	"/v2/devices",
	"/v2/devices/challenge",
	"/v2/devices/enrollment",
]);

function destination(request: Request, url: URL) {
	const paired =
		/^\/v2\/(host|viewer)\/([ABCDEFGHJKMNPQRT]{4}(?:-[ABCDEFGHJKMNPQRT]{4}){2})$/.exec(
			url.pathname,
		);

	if (
		paired &&
		request.headers.get("Origin") === url.origin &&
		request.headers.get("Upgrade")?.toLowerCase() === "websocket"
	) {
		return paired[2];
	}

	return null;
}

async function route(
	request: Request,
	{ url, env, email }: { url: URL; env: Env; email: string },
) {
	if (url.pathname.startsWith("/updates/")) {
		return download(request, env.UPDATES);
	}

	if (url.pathname === "/") {
		return root(url);
	}

	const target = destination(request, url);

	if (!target && !actions.has(url.pathname)) {
		return new Response(null, { status: 404 });
	}

	const result = await env.ATTEMPTS.limit({ key: email });

	if (!result.success) {
		return new Response(null, { status: 429 });
	}

	if (!target) {
		return management(request, { email, rooms: env.ROOMS });
	}

	const forwarded = new Request(request);
	forwarded.headers.delete("X-Receiver-Key");
	forwarded.headers.delete("X-Receiver-Permission");
	forwarded.headers.set("X-Verified-Email", email);

	const room = roomRoute({ target, handoff: url.search === "?handoff=1" });

	return env.ROOMS.getByName(`v2:${room}`).fetch(forwarded);
}

export const worker = {
	async fetch(...[request, env, { access }]) {
		const url = new URL(request.url);

		if (url.pathname === "/v2/resume") {
			return resume(request, { rooms: env.ROOMS, attempts: env.ATTEMPTS });
		}

		const identity = await access?.getIdentity();

		if (!identity?.email || !allowed(env.EMAIL, identity.email)) {
			return new Response("Forbidden", { status: 403 });
		}

		return route(request, { url, env, email: identity.email });
	},
} satisfies ExportedHandler<Env>;
