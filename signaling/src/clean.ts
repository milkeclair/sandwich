import type { Room } from "./index";
import { type Notice, notify } from "./notify";

const retryMs = 60_000;
export async function clean(
	storage: DurableObjectStorage,
	rooms: DurableObjectNamespace<Room>,
) {
	const sql = storage.sql;
	const batch = sql
		.exec<{ key: string; id: string }>("SELECT key,id FROM legacy LIMIT 20")
		.toArray();
	const notices = sql
		.exec<Notice>("SELECT key,room,nonce FROM notices LIMIT 20")
		.toArray();

	if (!batch.length && !notices.length) {
		return;
	}

	await storage.setAlarm(Date.now() + retryMs);
	await Promise.allSettled(
		batch.map(async ({ key, id }) => {
			await rooms.getByName("v2:" + id).forget(key);
			sql.exec("DELETE FROM legacy WHERE key=?", key);
		}),
	);
	await notify(storage, { rooms, notices });
}
