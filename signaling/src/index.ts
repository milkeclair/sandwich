import { DurableObject } from "cloudflare:workers";
import type { RateLimit } from "@cloudflare/workers-types";
import { allowed } from "./access";
import { clean } from "./clean";
import { directory } from "./directory";
import { management } from "./management";
import { notify } from "./notify";
import { pending } from "./pending";
import { Registration } from "./registration";
import { resume } from "./resume";
import type { Entry } from "./routes";
import { download } from "./updates";

const migrationDelayMs = 1_000;

interface Env {
	UPDATES?: Fetcher;
	EMAIL: string;
	ATTEMPTS: RateLimit;
	ROOMS: DurableObjectNamespace<Room>;
}

export default {
	async fetch(request, env, ctx) {
		const url = new URL(request.url);

		if (url.pathname === "/v2/resume") {
			return resume(request, env.ROOMS, env.ATTEMPTS);
		}

		const identity = await ctx.access?.getIdentity();

		if (!identity?.email || !allowed(env.EMAIL, identity.email)) {
			return new Response("Forbidden", { status: 403 });
		}

		if (url.pathname.startsWith("/updates/")) {
			return download(request, env.UPDATES);
		}

		if (url.pathname === "/") {
			return new Response("sandwich", {
				headers: {
					"Content-Type": "text/plain;charset=utf-8",
					"Cache-Control": "no-store",
					"Content-Security-Policy":
						"default-src 'none'; connect-src 'self' " +
						url.origin.replace(/^http/, "ws") +
						"; style-src 'unsafe-inline'; media-src blob:; frame-ancestors 'none'; base-uri 'none'",
					"Permissions-Policy":
						"camera=(), microphone=(), display-capture=(self)",
					"Referrer-Policy": "no-referrer",
				},
			});
		}

		if (
			url.pathname === "/v2/devices" ||
			url.pathname === "/v2/devices/challenge" ||
			url.pathname === "/v2/devices/enrollment"
		) {
			const result = await env.ATTEMPTS.limit({ key: identity.email });

			if (!result.success) {
				return new Response(null, { status: 429 });
			}

			return management(request, identity.email, env.ROOMS);
		}

		const paired =
			/^\/v2\/(host|viewer)\/([ABCDEFGHJKMNPQRT]{4}(?:-[ABCDEFGHJKMNPQRT]{4}){2})$/.exec(
				url.pathname,
			);

		if (
			paired &&
			request.headers.get("Origin") === url.origin &&
			request.headers.get("Upgrade")?.toLowerCase() === "websocket"
		) {
			const result = await env.ATTEMPTS.limit({ key: identity.email });

			if (!result.success) {
				return new Response(null, { status: 429 });
			}

			const forwarded = new Request(request);
			forwarded.headers.delete("X-Receiver-Key");
			forwarded.headers.delete("X-Receiver-Permission");
			forwarded.headers.set("X-Verified-Email", identity.email);

			return env.ROOMS.getByName("v2:" + paired[2]).fetch(forwarded);
		}

		return new Response(null, { status: 404 });
	},
} satisfies ExportedHandler<Env>;

export class Room extends DurableObject<Env> {
	private registration = new Registration(this.ctx, () =>
		this.env.ROOMS.getByName("devices"),
	);
	private registry?: ReturnType<typeof directory>;
	private get directory() {
		if (!this.registry) {
			this.registry = directory(this.ctx.storage);

			if (pending(this.ctx.storage.sql)) {
				this.ctx.waitUntil(
					this.ctx.storage.setAlarm(Date.now() + migrationDelayMs),
				);
			}
		}

		return this.registry;
	}
	issue(key: string) {
		return this.directory.recovery.issue(key);
	}
	async redeem(origin: string, payload: unknown) {
		const result = await this.directory.recovery.redeem(origin, payload);

		return result && allowed(this.env.EMAIL, result.owner) ? result : null;
	}
	attach(
		owner: string,
		device: Entry,
		room: string,
		nonce: string,
		permission?: string,
	) {
		if (
			permission &&
			!this.directory.recovery.accepts(device.key, permission)
		) {
			return "revoked";
		}

		if (!allowed(this.env.EMAIL, owner)) {
			return "revoked";
		}

		return this.directory.routes.attach({ owner, device }, { room, nonce });
	}
	leave(key: string, room: string, nonce: string) {
		this.directory.routes.leave(key, { room, nonce });
	}
	active(key: string, generation: string, permission?: string) {
		return allowed(
			this.env.EMAIL,
			this.directory.routes.owner(key, { generation, permission }),
		);
	}
	enrollment(owner: string, key: string) {
		return this.directory.enrollment(owner, key);
	}
	challenge(owner: string, key: string) {
		return this.directory.challenge(owner, key);
	}
	async manage(owner: string, origin: string, payload: unknown) {
		const result = await this.directory
			.manage(owner, { origin, input: payload })
			.catch(() => null);

		if (result?.rooms.length) {
			const notices = result.rooms.map((route) => ({
				...route,
				key: result.target,
			}));
			await notify(this.ctx.storage, { rooms: this.env.ROOMS, notices });
		}

		return result;
	}
	disconnect(key: string, nonce: string) {
		this.registration.disconnect(key, nonce);
	}
	webSocketMessage(ws: WebSocket, raw: string | ArrayBuffer) {
		return this.registration.message(ws, raw);
	}
	webSocketClose(ws: WebSocket) {
		return this.registration.close(ws);
	}
	webSocketError(ws: WebSocket) {
		return this.registration.close(ws);
	}
	forget(key: string) {
		const kv = this.ctx.storage.kv;

		if (kv.get("owner") === key) {
			kv.delete("owner");
		}
	}
	alarm() {
		if (this.ctx.id.equals(this.env.ROOMS.idFromName("devices"))) {
			// 旧版で予約したアラームが更新後の最初の呼び出しになる場合も台帳を初期化する。
			this.registry ??= directory(this.ctx.storage);

			return clean(this.ctx.storage, this.env.ROOMS);
		}

		return this.registration.alarm();
	}
	fetch(request: Request) {
		return this.registration.connect(request);
	}
}
