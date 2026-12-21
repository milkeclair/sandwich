import { z } from 'zod'
import { decode, deviceID } from './identity'
import { encoded } from './negotiation'

export type Entry = { key: string; id: string; name: string; seen: number }
const action = z
  .object({
    key: encoded,
    target: z.union([z.literal('list'), z.literal('enroll'), encoded]),
    nonce: z.uuid(),
    signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
  })
  .strict()

export class Directory {
  constructor(private sql: SqlStorage) {
    sql.exec(`CREATE TABLE IF NOT EXISTS devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, revoked INTEGER DEFAULT 0,
      nonce TEXT, issued INTEGER)`)
    const columns = sql.exec<{ name: string }>('PRAGMA table_info(devices)').toArray()
    if (!columns.some((column) => column.name === 'generation')) {
      sql.exec('ALTER TABLE devices ADD COLUMN generation TEXT')
      sql.exec('UPDATE devices SET generation=lower(hex(randomblob(16))) WHERE revoked=0')
    }
    sql.exec(`CREATE TABLE IF NOT EXISTS routes (
      key TEXT NOT NULL, room TEXT NOT NULL, nonce TEXT NOT NULL,
      PRIMARY KEY(key,room))`)
    sql.exec(`CREATE TABLE IF NOT EXISTS enrollments (
      owner TEXT NOT NULL, key TEXT NOT NULL, nonce TEXT NOT NULL, issued INTEGER NOT NULL,
      PRIMARY KEY(owner,key))`)
    sql.exec('CREATE INDEX IF NOT EXISTS by_owner ON devices(owner, revoked)')
  }

  attach(owner: string, device: Entry, room: string, nonce: string) {
    const { key, id, name, seen } = device
    const rows = this.sql.exec<{ generation: string }>(
      'UPDATE devices SET seen=?,name=? WHERE key=? AND owner=? AND id=? AND revoked=0 RETURNING generation',
      seen,
      name,
      key,
      owner,
      id,
    )
    const [record] = rows.toArray()
    if (!record)
      return this.sql.exec('SELECT 1 FROM devices WHERE key=?', key).toArray().length
        ? 'revoked'
        : 'unregistered'
    // 共有中でも一覧を管理する Durable Object は休止し、メモリ上の通知先は消える。
    this.sql.exec('INSERT OR REPLACE INTO routes(key,room,nonce) VALUES(?,?,?)', key, room, nonce)
    return record
  }

  leave(key: string, room: string, nonce: string) {
    // 遅れて届いた切断で同じ部屋の再接続先を消さない。
    this.sql.exec('DELETE FROM routes WHERE key=? AND room=? AND nonce=?', key, room, nonce)
  }

  active(key: string, generation: string) {
    return (
      this.sql
        .exec('SELECT 1 FROM devices WHERE key=? AND generation=? AND revoked=0', key, generation)
        .toArray().length === 1
    )
  }

  enrollment(owner: string, key: string) {
    const nonce = crypto.randomUUID()
    const now = Date.now()
    this.sql.exec('DELETE FROM enrollments WHERE issued<=?', now - 30000)
    this.sql.exec(
      'INSERT OR REPLACE INTO enrollments(owner,key,nonce,issued) VALUES(?,?,?,?)',
      owner,
      key,
      nonce,
      now,
    )
    return nonce
  }

  challenge(owner: string, key: string) {
    const nonce = crypto.randomUUID()
    this.sql.exec(
      'UPDATE devices SET nonce=?,issued=? WHERE owner=? AND key=? AND revoked=0',
      nonce,
      Date.now(),
      owner,
      key,
    )
    return nonce
  }

  async manage(owner: string, origin: string, input: unknown) {
    const { key, nonce, target, signature } = action.parse(input)
    const publicKey = await crypto.subtle.importKey('raw', decode(key), 'Ed25519', false, [
      'verify',
    ])
    const data = new TextEncoder().encode('sandwich/devices/' + origin + '/' + target + '/' + nonce)
    if (!(await crypto.subtle.verify('Ed25519', publicKey, decode(signature), data))) return null
    if (target === 'enroll') {
      const id = deviceID(await crypto.subtle.digest('SHA-256', decode(key)))
      const now = Date.now()
      const issued = this.sql.exec(
        'DELETE FROM enrollments WHERE owner=? AND key=? AND nonce=? AND issued>? RETURNING key',
        owner,
        key,
        nonce,
        now - 30000,
      )
      if (!issued.toArray().length) return null
      const created = this.sql.exec(
        "INSERT OR IGNORE INTO devices(key,owner,id,name,seen,generation) VALUES(?,?,?,'',?,lower(hex(randomblob(16)))) RETURNING key",
        key,
        owner,
        id,
        now,
      )
      if (!created.toArray().length) return null
      return { devices: [], rooms: [], target }
    }
    const used = this.sql.exec(
      `UPDATE devices SET nonce=NULL WHERE owner=? AND key=? AND nonce=?
       AND revoked=0 AND issued>? RETURNING key`,
      owner,
      key,
      nonce,
      Date.now() - 30000,
    )
    if (!used.toArray().length || key === target) return null
    if (target === 'list') {
      const devices = this.sql
        .exec<Entry>(
          'SELECT key,id,name,seen FROM devices WHERE owner=? AND revoked=0 ORDER BY seen DESC',
          owner,
        )
        .toArray()
      return { devices, rooms: [], target }
    }
    const removed = this.sql.exec(
      `UPDATE devices SET revoked=1,nonce=NULL,name='',seen=0 WHERE owner=? AND key=? RETURNING key`,
      owner,
      target,
    )
    if (!removed.toArray().length) return null
    this.sql.exec('DELETE FROM enrollments WHERE key=?', target)
    const rooms = this.sql
      .exec<{ room: string; nonce: string }>(
        'DELETE FROM routes WHERE key=? RETURNING room,nonce',
        target,
      )
      .toArray()
    return { devices: [], rooms, target }
  }
}
