export function remove(
	sql: SqlStorage,
	{
		owner,
		subject,
		generation,
	}: { owner: string; subject: string; generation: string },
) {
	const removed = sql.exec<{ id: string }>(
		"DELETE FROM devices WHERE owner=? AND key=? AND generation=? RETURNING id",
		owner,
		subject,
		generation,
	);
	const [deleted] = removed.toArray();

	if (!deleted) {
		return null;
	}

	sql.exec("DELETE FROM enrollments WHERE key=?", subject);
	sql.exec(
		"INSERT INTO notices(key,room,nonce) SELECT key,room,nonce FROM routes WHERE key=?",
		subject,
	);
	const rooms = sql
		.exec<{ room: string; nonce: string }>(
			"DELETE FROM routes WHERE key=? RETURNING room,nonce",
			subject,
		)
		.toArray();

	return { devices: [], rooms, target: subject };
}
