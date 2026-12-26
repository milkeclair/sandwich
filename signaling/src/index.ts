import { DurableObject } from "cloudflare:workers";
import { allowed } from "./access";
import { clean } from "./clean";
import { directory } from "./directory";
import { type HandoffPeer, handoffPeer } from "./handoff";
import { notify } from "./notify";
import { pending } from "./pending";
import { type Registry, registration } from "./registration";
import type { Entry } from "./routes";
import { type Env, worker } from "./worker";

type Attachment = {
	device: Entry;
	room: string;
	nonce: string;
	permission?: string;
};
const migrationDelayMs = 1_000;

export default worker;

// biome-ignore lint/plugin: Cloudflare の RPC には既定の HTTP ハンドラーと同じ入口から DurableObject の派生クラスを公開する必要がある。
export class Room extends DurableObject<Env> {
	private registryFor = (target?: string): Registry =>
		this.env.ROOMS.getByName(target ? `v2:${target}` : "devices");
	private registration = registration(this.ctx, this.registryFor);
	private approveHandoff = handoffPeer({
		get: (role) => this.ctx.getWebSockets(role)[0],
		valid: ({ device, generation, permission }) =>
			device && generation
				? this.registryFor().active(device.key, { generation, permission })
				: undefined,
	});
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
	attach(owner: string, { device, room, nonce, permission }: Attachment) {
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
	leave(key: string, route: { room: string; nonce: string }) {
		this.directory.routes.leave(key, route);
	}
	active(key: string, access: { generation: string; permission?: string }) {
		return allowed(this.env.EMAIL, this.directory.routes.owner(key, access));
	}
	enrollment(owner: string, key: string) {
		return this.directory.enrollment(owner, key);
	}
	challenge(owner: string, key: string) {
		return this.directory.challenge(owner, key);
	}
	async manage(owner: string, request: { origin: string; input: unknown }) {
		const result = await this.directory
			.manage(owner, request)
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
	handoff(peer: HandoffPeer) {
		return this.approveHandoff(peer);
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
