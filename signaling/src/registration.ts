import { readSession, type State } from "./connection";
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
			const session = readSession(ws);

			if (session.device?.key === key && session.nonce === nonce) {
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
			(role === "viewer" && host && readSession(host).stage !== "waiting")
		) {
			return new Response(null, { status: 409 });
		}

		const pair = new WebSocketPair();
		const ws = pair[1];
		const session: State = {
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
			session.permission = permission;
			session.receiverKey = request.headers.get("X-Receiver-Key") ?? "";
		}

		this.ctx.acceptWebSocket(ws, [role]);
		ws.serializeAttachment(session);
		await this.ctx.storage.setAlarm(session.expires);
		send(ws, { type: "challenge", nonce: session.nonce, version, lease: true });

		return new Response(null, { status: 101, webSocket: pair[0] });
	}
	private async verify(ws: WebSocket, session: State, raw: unknown) {
		const { id, proof } = await verifyDevice(raw, session);

		if (
			session.expires <= Date.now() ||
			readSession(ws).stage !== "challenge" ||
			this.get(session.role) !== ws
		) {
			throw Error();
		}

		if (
			session.role === "host"
				? id !== session.target
				: id === session.target || !proof.commitment
		) {
			throw Error();
		}

		if (
			session.permission &&
			(session.receiverKey !== proof.key || session.role !== "host")
		) {
			throw Error();
		}

		session.lease = proof.lease;
		session.viewerRevocation = proof.viewerRevocation;
		session.device = { id, key: proof.key };
		ws.serializeAttachment(session);
		const result = await this.registry().attach(session.email, {
			device: { ...session.device, name: proof.name ?? "", seen: Date.now() },
			room: session.target,
			nonce: session.nonce,
			permission: session.permission,
		});

		if (typeof result === "string") {
			return this.end(ws, result);
		}

		session.generation = result.generation;

		if (
			session.expires <= Date.now() ||
			ws.readyState !== 1 ||
			readSession(ws).stage !== "challenge"
		) {
			throw Error();
		}

		session.session = proof.nonce;

		if (session.role === "host") {
			session.expires = 0;
			session.stage = "waiting";
			ws.serializeAttachment(session);
			send(ws, { type: "ready" });

			return;
		}

		const host = this.get("host");

		if (!host) {
			throw Error();
		}

		const owner = readSession(host);

		if (owner.stage !== "waiting" || !owner.device || !owner.generation) {
			throw Error();
		}

		if (!(await this.valid(owner))) {
			this.end(host, "revoked");

			return this.end(ws, "denied");
		}

		if (!(await this.valid(session))) {
			return this.end(ws, "revoked");
		}

		if (host.readyState !== 1 || ws.readyState !== 1) {
			throw Error();
		}

		const binding = [owner.generation, session.generation].sort().join("");
		owner.partner = session.nonce;
		session.partner = owner.nonce;
		owner.stage = session.stage = "introduced";
		owner.expires = session.expires = Date.now() + approvalMs;
		host.serializeAttachment(owner);
		ws.serializeAttachment(session);
		await this.ctx.storage.setAlarm(session.expires);
		send(ws, {
			type: "owner",
			binding,
			device: owner.device,
			nonce: owner.session,
		});
		send(host, {
			type: "request",
			binding,
			commitment: proof.commitment,
			device: session.device,
			email: session.email,
			nonce: session.session,
			name: proof.name,
		});
	}
	private valid(session: State) {
		return (
			session.device &&
			session.generation &&
			this.registry().active(session.device.key, {
				generation: session.generation,
				permission: session.permission,
			})
		);
	}
	async message(ws: WebSocket, raw: string | ArrayBuffer) {
		try {
			const session = readSession(ws);

			if (
				typeof raw !== "string" ||
				raw.length > messageLimit ||
				(session.expires && session.expires <= Date.now())
			) {
				throw Error();
			}

			const msg = JSON.parse(raw);

			if (session.stage === "challenge") {
				return await this.verify(ws, session, msg);
			}

			const other = this.get(session.role === "host" ? "viewer" : "host");

			if (!other) {
				throw Error();
			}

			const peer = readSession(other);

			if (
				session.partner !== peer.nonce ||
				peer.partner !== session.nonce ||
				session.stage !== peer.stage ||
				!session.device ||
				!peer.device
			) {
				throw Error();
			}

			if (
				session.role === "host" &&
				(session.stage === "pending" || session.stage === "comparing") &&
				msg.type === "reject"
			) {
				if (
					session.stage === "pending" &&
					msg.reason === "screen_unavailable"
				) {
					return this.end(ws, "screen_unavailable");
				}

				return this.end(
					ws,
					msg.reason === "approval_required" ? "approval_required" : "rejected",
				);
			}

			const [next, signal] = advance(
				{ role: session.role, stage: session.stage },
				msg,
			);

			if (next === "offered" || next === "active") {
				if (!(await this.valid(session))) {
					return this.end(ws, "revoked");
				}

				if (!(await this.valid(peer))) {
					return this.end(other, "revoked");
				}

				if (
					ws.readyState !== 1 ||
					other.readyState !== 1 ||
					readSession(ws).stage !== session.stage
				) {
					throw Error();
				}
			}

			session.stage = peer.stage = next;

			if (next === "active") {
				session.expires = peer.expires = 0;
			}

			ws.serializeAttachment(session);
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
		const session = readSession(ws);
		const other = this.get(session.role === "host" ? "viewer" : "host");

		if (
			other &&
			!(session.stage === "challenge" && session.role === "viewer")
		) {
			const peer = readSession(other);

			if (peer.nonce === session.partner && peer.partner === session.nonce) {
				const lost =
					reason === "revoked" && peer.role === "host" && peer.viewerRevocation;
				other.close(normalClose, lost ? "viewer_revoked" : reason);
			}
		}

		ws.close(normalClose, reason);
	}
	async close(ws: WebSocket) {
		const session = readSession(ws);
		this.end(ws);

		if (session.device) {
			await this.registry().leave(session.device.key, {
				room: session.target,
				nonce: session.nonce,
			});
		}
	}
	async alarm() {
		const sockets = this.ctx.getWebSockets();

		for (const ws of sockets) {
			const session = readSession(ws);

			if (session.expires && session.expires <= Date.now()) {
				this.end(ws, "timeout");
			}

			const waiting = session.stage === "waiting" && session.permission;

			if (
				waiting ||
				(session.stage === "active" && sockets.length === 2 && session.device)
			) {
				await this.ctx.storage.setAlarm(Date.now() + renewalMs);

				if (!(await this.valid(session))) {
					return this.end(ws, "revoked");
				}
			}
		}

		if (sockets.length !== 2) {
			return;
		}

		for (const ws of sockets) {
			const session = readSession(ws);

			if (session.lease && session.stage === "active" && ws.readyState === 1) {
				send(ws, { type: "lease" });
			}
		}
	}
}
