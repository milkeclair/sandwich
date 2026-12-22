import { action } from "./action";
import { decode } from "./decode";
import { deviceId } from "./deviceId";
import { migrate } from "./migration";
import { recovery } from "./recovery";
import { remove } from "./remove";
import { type Entry, routes } from "./routes";
import { verifySignature } from "./verifySignature";

const challengeMs = 30_000;
const retryMs = 5_000;
type Claim = { owner: string; key: string; nonce: string; target: string };
async function enroll(sql: SqlStorage, { owner, key, nonce, target }: Claim) {
	const id = deviceId(await crypto.subtle.digest("SHA-256", decode(key)));
	const now = Date.now();
	const issued = sql.exec(
		"DELETE FROM enrollments WHERE owner=? AND key=? AND nonce=? AND issued>? RETURNING key",
		owner,
		key,
		nonce,
		now - challengeMs,
	);

	if (!issued.toArray().length) {
		return null;
	}

	const created = sql.exec(
		"INSERT OR IGNORE INTO devices(key,owner,id,name,seen,generation,receiver,permission) VALUES(?,?,?,'',?,lower(hex(randomblob(16))),?,lower(hex(randomblob(16)))) RETURNING key",
		key,
		owner,
		id,
		now,
		target === "enroll-host" ? 1 : 0,
	);

	if (!created.toArray().length) {
		return null;
	}

	return { devices: [], rooms: [], target };
}

function list(sql: SqlStorage, owner: string) {
	const devices = sql
		.exec<Entry & { generation: string; receiver: number }>(
			"SELECT key,id,name,seen,generation,receiver FROM devices WHERE owner=? ORDER BY seen DESC",
			owner,
		)
		.toArray();

	const entries = [];

	for (const { receiver, ...entry } of devices) {
		entries.push({ ...entry, receiver: receiver === 1 });
	}

	return entries;
}

type Change = {
	owner: string;
	key: string;
	target: string;
	subject: string;
	generation: string;
};
function change(
	sql: SqlStorage,
	{ owner, key, target, subject, generation }: Change,
) {
	const receiver = subject === "host" ? 1 : 0;
	const changed = sql.exec(
		"UPDATE devices SET receiver=?,permission=lower(hex(randomblob(16))) WHERE owner=? AND key=? AND generation=? AND receiver<>? RETURNING key",
		receiver,
		owner,
		key,
		generation,
		receiver,
	);

	if (!changed.toArray().length) {
		return null;
	}

	return { devices: [], rooms: [], target };
}

async function manage(
	storage: DurableObjectStorage,
	{ owner, origin, input }: { owner: string; origin: string; input: unknown },
) {
	const { sql } = storage;
	const { key, nonce, target, signature } = action.parse(input);
	const message = ["sandwich/devices", origin, target, nonce].join("/");

	if (!(await verifySignature(decode(key), { message, signature }))) {
		return null;
	}

	if (target === "enroll" || target === "enroll-host") {
		return enroll(sql, { owner, key, nonce, target });
	}

	const used = sql.exec(
		`UPDATE devices SET nonce=NULL WHERE owner=? AND key=? AND nonce=?
       AND issued>? RETURNING key`,
		owner,
		key,
		nonce,
		Date.now() - challengeMs,
	);

	if (!used.toArray().length) {
		return null;
	}

	if (target === "list") {
		return { devices: list(sql, owner), rooms: [], target };
	}

	return update(storage, { owner, key, target });
}

async function update(
	storage: DurableObjectStorage,
	{ owner, key, target }: Pick<Claim, "owner" | "key" | "target">,
) {
	const { sql } = storage;
	const [subject, generation] = target.split(".");

	if (subject === "host" || subject === "viewer") {
		return change(sql, { owner, key, target, subject, generation });
	}

	if (subject === key) {
		return null;
	}

	const result = storage.transactionSync(() =>
		remove(sql, { owner, subject, generation }),
	);

	if (result?.rooms.length) {
		await storage.setAlarm(Date.now() + retryMs);
	}

	return result;
}

export function directory(storage: DurableObjectStorage) {
	const { sql } = storage;
	storage.transactionSync(() => migrate(sql));
	function enrollment(owner: string, key: string) {
		const nonce = crypto.randomUUID();
		const now = Date.now();
		sql.exec("DELETE FROM enrollments WHERE issued<=?", now - challengeMs);
		sql.exec(
			"INSERT OR REPLACE INTO enrollments(owner,key,nonce,issued) VALUES(?,?,?,?)",
			owner,
			key,
			nonce,
			now,
		);

		return nonce;
	}

	function challenge(owner: string, key: string) {
		const nonce = crypto.randomUUID();
		sql.exec(
			"UPDATE devices SET nonce=?,issued=? WHERE owner=? AND key=?",
			nonce,
			Date.now(),
			owner,
			key,
		);

		return nonce;
	}

	return {
		routes: routes(sql),
		recovery: recovery(sql),
		enrollment,
		challenge,
		manage: (
			owner: string,
			{ origin, input }: { origin: string; input: unknown },
		) => manage(storage, { owner, origin, input }),
	};
}
