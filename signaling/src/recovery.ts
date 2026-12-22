import { z } from "zod";
import { decode } from "./decode";
import { deviceId } from "./deviceId";
import { encoded } from "./encoded";

const challengeMs = 30_000;
const challengeLimit = 256;

const request = z.object({
	key: encoded,
	nonce: z.uuid(),
	signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
});

export class Recovery {
	constructor(private sql: SqlStorage) {}

	accepts(key: string, permission: string) {
		return (
			this.sql
				.exec(
					"SELECT 1 FROM devices WHERE key=? AND receiver=1 AND permission=?",
					key,
					permission,
				)
				.toArray().length > 0
		);
	}

	issue(key: string) {
		const now = Date.now();
		this.sql.exec("DELETE FROM challenges WHERE issued<=?", now - challengeMs);

		if (
			this.sql
				.exec<{ total: number }>("SELECT COUNT(*) AS total FROM challenges")
				.one().total >= challengeLimit
		) {
			return null;
		}

		const nonce = crypto.randomUUID();
		// 未登録でも同じ応答を返し、公開鍵から登録の有無を判別できないようにする。
		this.sql.exec(
			`INSERT INTO challenges(nonce,permission,issued)
       SELECT ?,COALESCE((SELECT permission FROM devices WHERE key=? AND receiver=1),''),?`,
			nonce,
			key,
			now,
		);

		return nonce;
	}

	async redeem(origin: string, input: unknown) {
		const valid = await verify(origin, input).catch(() => null);

		if (!valid) {
			return null;
		}

		const { key, nonce, id } = valid;
		const [proof] = this.sql
			.exec<{ permission: string }>(
				"DELETE FROM challenges WHERE nonce=? AND issued>? RETURNING permission",
				nonce,
				Date.now() - challengeMs,
			)
			.toArray();

		if (!proof?.permission) {
			return null;
		}

		const [device] = this.sql
			.exec<{ owner: string; permission: string; generation: string }>(
				"SELECT owner,permission,generation FROM devices WHERE key=? AND id=? AND receiver=1 AND permission=?",
				key,
				id,
				proof.permission,
			)
			.toArray();

		return device ? { ...device, key, id } : null;
	}
}

async function verify(origin: string, input: unknown) {
	const { key, nonce, signature } = request.parse(input);
	const raw = decode(key);
	const publicKey = await crypto.subtle.importKey(
		"raw",
		raw,
		"Ed25519",
		false,
		["verify"],
	);
	const id = deviceId(await crypto.subtle.digest("SHA-256", raw));
	const message = new TextEncoder().encode(
		["sandwich/resume/v1", origin, id, nonce].join("/"),
	);

	if (
		!(await crypto.subtle.verify(
			"Ed25519",
			publicKey,
			decode(signature),
			message,
		))
	) {
		return null;
	}

	return { key, id, nonce };
}
