import type { Room } from './index'

export function migrate(sql: SqlStorage) {
  sql.exec(`CREATE TABLE IF NOT EXISTS devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, generation TEXT NOT NULL,
      nonce TEXT, issued INTEGER)`)
  sql.exec(`CREATE TABLE IF NOT EXISTS routes (
      key TEXT NOT NULL, room TEXT NOT NULL, nonce TEXT NOT NULL,
      PRIMARY KEY(key,room))`)
  sql.exec(`CREATE TABLE IF NOT EXISTS enrollments (
      owner TEXT NOT NULL, key TEXT NOT NULL, nonce TEXT NOT NULL, issued INTEGER NOT NULL,
      PRIMARY KEY(owner,key))`)
  sql.exec('CREATE TABLE IF NOT EXISTS legacy(key TEXT PRIMARY KEY, id TEXT NOT NULL)')
  const columns = sql.exec<{ name: string }>('PRAGMA table_info(devices)').toArray()
  if (columns.some((column) => column.name === 'revoked')) {
    sql.exec('INSERT OR IGNORE INTO legacy SELECT key,id FROM devices')
    sql.exec('DROP INDEX IF EXISTS by_owner')
    sql.exec('DELETE FROM routes WHERE key IN (SELECT key FROM devices WHERE revoked=1)')
    sql.exec('DELETE FROM enrollments WHERE key IN (SELECT key FROM devices WHERE revoked=1)')
    sql.exec('DELETE FROM devices WHERE revoked=1')
    sql.exec('ALTER TABLE devices DROP COLUMN revoked')
  }
  if (!columns.some((column) => column.name === 'generation')) {
    sql.exec('ALTER TABLE devices ADD COLUMN generation TEXT')
    sql.exec('UPDATE devices SET generation=lower(hex(randomblob(16)))')
  }
  sql.exec('CREATE INDEX IF NOT EXISTS by_owner ON devices(owner)')
  sql.exec('CREATE UNIQUE INDEX IF NOT EXISTS by_id ON devices(id)')
}

export function pending(sql: SqlStorage) {
  return sql.exec('SELECT 1 FROM legacy LIMIT 1').toArray().length > 0
}

export async function clean(storage: DurableObjectStorage, rooms: DurableObjectNamespace<Room>) {
  const sql = storage.sql
  const batch = sql
    .exec<{ key: string; id: string }>('SELECT key,id FROM legacy LIMIT 20')
    .toArray()
  if (!batch.length) return
  await storage.setAlarm(Date.now() + 60000)
  await Promise.all(
    batch.map(async ({ key, id }) => {
      await rooms.getByName('v2:' + id).forget(key)
      sql.exec('DELETE FROM legacy WHERE key=?', key)
    }),
  )
  if (!pending(sql)) await storage.deleteAlarm()
}
