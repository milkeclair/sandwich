export function pending(sql: SqlStorage) {
	return (
		sql
			.exec("SELECT 1 FROM legacy UNION ALL SELECT 1 FROM notices LIMIT 1")
			.toArray().length > 0
	);
}
