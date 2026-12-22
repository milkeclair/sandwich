export function migrate(sql: SqlStorage) {
	sql.exec(`CREATE TABLE IF NOT EXISTS devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, generation TEXT NOT NULL,
      receiver INTEGER NOT NULL DEFAULT 0,
      nonce TEXT, issued INTEGER)`);
	sql.exec(`CREATE TABLE IF NOT EXISTS routes (
      key TEXT NOT NULL, room TEXT NOT NULL, nonce TEXT NOT NULL,
      PRIMARY KEY(key,room))`);
	sql.exec(`CREATE TABLE IF NOT EXISTS enrollments (
      owner TEXT NOT NULL, key TEXT NOT NULL, nonce TEXT NOT NULL, issued INTEGER NOT NULL,
      PRIMARY KEY(owner,key))`);
	sql.exec(
		"CREATE TABLE IF NOT EXISTS notices(key TEXT NOT NULL,room TEXT NOT NULL,nonce TEXT PRIMARY KEY)",
	);
	sql.exec(
		"CREATE TABLE IF NOT EXISTS legacy(key TEXT PRIMARY KEY, id TEXT NOT NULL)",
	);
	upgrade(sql);
	sql.exec(`CREATE TABLE IF NOT EXISTS challenges (
      nonce TEXT PRIMARY KEY, permission TEXT NOT NULL, issued INTEGER NOT NULL)`);
	sql.exec("CREATE INDEX IF NOT EXISTS by_owner ON devices(owner)");
	sql.exec("CREATE UNIQUE INDEX IF NOT EXISTS by_id ON devices(id)");
}

function upgrade(sql: SqlStorage) {
	const columns = sql
		.exec<{ name: string }>("PRAGMA table_info(devices)")
		.toArray();

	if (columns.some((column) => column.name === "revoked")) {
		sql.exec("INSERT OR IGNORE INTO legacy SELECT key,id FROM devices");
		sql.exec("DROP INDEX IF EXISTS by_owner");
		sql.exec(
			"DELETE FROM routes WHERE key IN (SELECT key FROM devices WHERE revoked=1)",
		);
		sql.exec(
			"DELETE FROM enrollments WHERE key IN (SELECT key FROM devices WHERE revoked=1)",
		);
		sql.exec("DELETE FROM devices WHERE revoked=1");
		sql.exec("ALTER TABLE devices DROP COLUMN revoked");
	}

	if (!columns.some((column) => column.name === "generation")) {
		sql.exec("ALTER TABLE devices ADD COLUMN generation TEXT");
		sql.exec("UPDATE devices SET generation=lower(hex(randomblob(16)))");
	}

	if (!columns.some((column) => column.name === "receiver")) {
		sql.exec(
			"ALTER TABLE devices ADD COLUMN receiver INTEGER NOT NULL DEFAULT 0",
		);
	}

	if (!columns.some((column) => column.name === "permission")) {
		sql.exec("ALTER TABLE devices ADD COLUMN permission TEXT");
		sql.exec(
			"UPDATE devices SET permission=lower(hex(randomblob(16))) WHERE receiver=1",
		);
	}
}
