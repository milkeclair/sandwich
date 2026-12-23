export type Entry = { key: string; id: string; name: string; seen: number };
type Route = { room: string; nonce: string };
export function routes(sql: SqlStorage) {
	function attach(
		{ owner, device }: { owner: string; device: Entry },
		{ room, nonce }: Route,
	) {
		const { key, id, name, seen } = device;
		const rows = sql.exec<{ generation: string }>(
			"UPDATE devices SET seen=?,name=? WHERE key=? AND owner=? AND id=? RETURNING generation",
			seen,
			name,
			key,
			owner,
			id,
		);
		const [record] = rows.toArray();

		if (!record) {
			return sql.exec("SELECT 1 FROM devices WHERE key=?", key).toArray().length
				? "revoked"
				: "unregistered";
		}
		// 共有中でも一覧を管理する Durable Object は休止し、メモリ上の通知先は消える。

		sql.exec(
			"INSERT OR REPLACE INTO routes(key,room,nonce) VALUES(?,?,?)",
			key,
			room,
			nonce,
		);

		return record;
	}

	function leave(key: string, { room, nonce }: Route) {
		// 遅れて届いた切断で同じ部屋の再接続先を消さない。
		sql.exec(
			"DELETE FROM routes WHERE key=? AND room=? AND nonce=?",
			key,
			room,
			nonce,
		);
	}

	return {
		attach,
		leave,
		owner: (key: string, access: { generation: string; permission?: string }) =>
			lookup(sql, { key, ...access }),
	};
}

function lookup(
	sql: SqlStorage,
	{
		key,
		generation,
		permission,
	}: { key: string; generation: string; permission?: string },
) {
	const [record] = sql
		.exec<{ owner: string }>(
			`SELECT owner FROM devices WHERE key=? AND generation=?
         AND (? IS NULL OR (receiver=1 AND permission=?))`,
			key,
			generation,
			permission ?? null,
			permission ?? null,
		)
		.toArray();

	return record?.owner;
}
