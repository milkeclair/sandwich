import { type State, state } from "./connection";
import { verifyDevice } from "./identity";
import type { Room } from "./index";
import { advance } from "./negotiation";
import { version } from "./release";

const messageLimit = 60_000;
const challengeMs = 30_000;
const normalClose = 1_000;
const renewalMs = 30_000;
const approvalMs = 60_000;

function send(ws: WebSocket, value: object) {
	ws.send(JSON.stringify(value));
}
export class Registration {
	constructor(
		private ctx: DurableObjectState,
		private registry: () => DurableObjectStub<Room>,
	) {}
	disconnect(key: string, nonce: string) {
		for (const ws of this.ctx.getWebSockets()) {
			const s = state(ws);

			if (s.device?.key === key && s.nonce === nonce) {
				this.end(ws, "revoked");
			}
		}
	}
	private get(role: string) {
		return this.ctx.getWebSockets(role)[0];
	}
	async connect(request: Request) {
		const url = new URL(request.url);
		const role = url.pathname.startsWith("/v2/host/") ? "host" : "viewer";
		const target = url.pathname.split("/").pop();
		const email = request.headers.get("X-Verified-Email");

		if (!target || !email) {
			return new Response(null, { status: 403 });
		}

		const host = this.get("host");

		if (role === "viewer" && !host) {
			return new Response(null, { status: 404 });
		}

		if (
			this.get(role) ||
			(role === "viewer" && host && state(host).stage !== "waiting")
		) {
			return new Response(null, { status: 409 });
		}

		const pair = new WebSocketPair();
		const ws = pair[1];
		const s: State = {
			role,
			target,
			email,
			stage: "challenge",
			origin: url.origin + "/",
			nonce: crypto.randomUUID(),
			expires: Date.now() + challengeMs,
		};
		const permission = request.headers.get("X-Receiver-Permission");

		if (permission) {
			s.permission = permission;
			s.receiverKey = request.headers.get("X-Receiver-Key") ?? "";
		}

		this.ctx.acceptWebSocket(ws, [role]);
		ws.serializeAttachment(s);
		await this.ctx.storage.setAlarm(s.expires);
		send(ws, { type: "challenge", nonce: s.nonce, version, lease: true });

		return new Response(null, { status: 101, webSocket: pair[0] });
	}
	private async verify(ws: WebSocket, s: State, raw: unknown) {
		const { id, proof: m } = await verifyDevice(raw, s);

		if (
			s.expires <= Date.now() ||
			state(ws).stage !== "challenge" ||
			this.get(s.role) !== ws
		) {
			throw Error();
		}

		if (
			s.role === "host" ? id !== s.target : id === s.target || !m.commitment
		) {
			throw Error();
		}

		if (s.permission && (s.receiverKey !== m.key || s.role !== "host")) {
			throw Error();
		}

		s.lease = m.lease;
		s.viewerRevocation = m.viewerRevocation;
		s.device = { id, key: m.key };
		ws.serializeAttachment(s);
		const result = await this.registry().attach(
			s.email,
			{ ...s.device, name: m.name ?? "", seen: Date.now() },
			s.target,
			s.nonce,
			s.permission,
		);

		if (typeof result === "string") {
			return this.end(ws, result);
		}

		s.generation = result.generation;

		if (
			s.expires <= Date.now() ||
			ws.readyState !== 1 ||
			state(ws).stage !== "challenge"
		) {
			throw Error();
		}

		s.session = m.nonce;

		if (s.role === "host") {
			s.expires = 0;
			s.stage = "waiting";
			ws.serializeAttachment(s);
			send(ws, { type: "ready" });

			return;
		}

		const host = this.get("host");

		if (!host) {
			throw Error();
		}

		const owner = state(host);

		if (owner.stage !== "waiting" || !owner.device || !owner.generation) {
			throw Error();
		}

		if (!(await this.valid(owner))) {
			this.end(host, "revoked");

			return this.end(ws, "denied");
		}

		if (!(await this.valid(s))) {
			return this.end(ws, "revoked");
		}

		if (host.readyState !== 1 || ws.readyState !== 1) {
			throw Error();
		}

		const binding = [owner.generation, s.generation].sort().join("");
		owner.partner = s.nonce;
		s.partner = owner.nonce;
		owner.stage = s.stage = "introduced";
		owner.expires = s.expires = Date.now() + approvalMs;
		host.serializeAttachment(owner);
		ws.serializeAttachment(s);
		await this.ctx.storage.setAlarm(s.expires);
		send(ws, {
			type: "owner",
			binding,
			device: owner.device,
			nonce: owner.session,
		});
		send(host, {
			type: "request",
			binding,
			commitment: m.commitment,
			device: s.device,
			email: s.email,
			nonce: s.session,
			name: m.name,
		});
	}
	private valid(s: State) {
		return (
			s.device &&
			s.generation &&
			this.registry().active(s.device.key, s.generation, s.permission)
		);
	}
	async message(ws: WebSocket, raw: string | ArrayBuffer) {
		try {
			const s = state(ws);

			if (
				typeof raw !== "string" ||
				raw.length > messageLimit ||
				(s.expires && s.expires <= Date.now())
			) {
				throw Error();
			}

			const msg = JSON.parse(raw);

			if (s.stage === "challenge") {
				return await this.verify(ws, s, msg);
			}

			const other = this.get(s.role === "host" ? "viewer" : "host");

			if (!other) {
				throw Error();
			}

			const peer = state(other);

			if (
				s.partner !== peer.nonce ||
				peer.partner !== s.nonce ||
				s.stage !== peer.stage ||
				!s.device ||
				!peer.device
			) {
				throw Error();
			}

			if (
				s.role === "host" &&
				(s.stage === "pending" || s.stage === "comparing") &&
				msg.type === "reject"
			) {
				if (s.stage === "pending" && msg.reason === "screen_unavailable") {
					return this.end(ws, "screen_unavailable");
				}

				return this.end(
					ws,
					msg.reason === "approval_required" ? "approval_required" : "rejected",
				);
			}

			const [next, signal] = advance(s.role, s.stage, msg);

			if (next === "offered" || next === "active") {
				if (!(await this.valid(s))) {
					return this.end(ws, "revoked");
				}

				if (!(await this.valid(peer))) {
					return this.end(other, "revoked");
				}

				if (
					ws.readyState !== 1 ||
					other.readyState !== 1 ||
					state(ws).stage !== s.stage
				) {
					throw Error();
				}
			}

			s.stage = peer.stage = next;

			if (next === "active") {
				s.expires = peer.expires = 0;
			}

			ws.serializeAttachment(s);
			other.serializeAttachment(peer);
			send(other, signal);

			if (next === "active") {
				await this.ctx.storage.setAlarm(Date.now() + renewalMs);
			}
		} catch {
			this.end(ws, "invalid");
		}
	}
	end(ws: WebSocket, reason = "ended") {
		const s = state(ws);
		const other = this.get(s.role === "host" ? "viewer" : "host");

		if (other && !(s.stage === "challenge" && s.role === "viewer")) {
			const peer = state(other);

			if (peer.nonce === s.partner && peer.partner === s.nonce) {
				const lost =
					reason === "revoked" && peer.role === "host" && peer.viewerRevocation;
				other.close(normalClose, lost ? "viewer_revoked" : reason);
			}
		}

		ws.close(normalClose, reason);
	}
	async close(ws: WebSocket) {
		const s = state(ws);
		this.end(ws);

		if (s.device) {
			await this.registry().leave(s.device.key, s.target, s.nonce);
		}
	}
	async alarm() {
		const sockets = this.ctx.getWebSockets();

		for (const ws of sockets) {
			const s = state(ws);

			if (s.expires && s.expires <= Date.now()) {
				this.end(ws, "timeout");
			}

			const waiting = s.stage === "waiting" && s.permission;

			if (
				waiting ||
				(s.stage === "active" && sockets.length === 2 && s.device)
			) {
				await this.ctx.storage.setAlarm(Date.now() + renewalMs);

				if (!(await this.valid(s))) {
					return this.end(ws, "revoked");
				}
			}
		}

		if (sockets.length !== 2) {
			return;
		}

		for (const ws of sockets) {
			const s = state(ws);

			if (s.lease && s.stage === "active" && ws.readyState === 1) {
				send(ws, { type: "lease" });
			}
		}
	}
}
