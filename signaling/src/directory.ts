import { z } from 'zod'
import { encoded } from './negotiation'

export type Entry = { key: string; id: string; name: string; seen: number }
const action = z
  .object({
    key: encoded,
    target: z.union([z.literal('list'), encoded]),
    nonce: z.uuid(),
    signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
  })
  .strict()

export function decode(value: string) {
  const text = atob(value.replaceAll('-', '+').replaceAll('_', '/'))
  if (btoa(text).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '') !== value)
    throw Error()
  return Uint8Array.from(text, (c) => c.charCodeAt(0))
}

export class Directory {
  constructor(private sql: SqlStorage) {
    sql.exec(`CREATE TABLE IF NOT EXISTS devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, revoked INTEGER DEFAULT 0,
      nonce TEXT, issued INTEGER)`)
    sql.exec(`CREATE TABLE IF NOT EXISTS routes (
      key TEXT NOT NULL, room TEXT NOT NULL, nonce TEXT NOT NULL,
      PRIMARY KEY(key,room))`)
    sql.exec('CREATE INDEX IF NOT EXISTS by_owner ON devices(owner, revoked)')
  }

  register(owner: string, device: Entry, room: string, nonce: string) {
    const { key, id, name, seen } = device
    const result = this.sql.exec(
      `INSERT INTO devices(key,owner,id,name,seen) VALUES(?,?,?,?,?)
      ON CONFLICT(key) DO UPDATE SET seen=excluded.seen,name=excluded.name
      WHERE owner=excluded.owner AND revoked=0 RETURNING key`,
      key,
      owner,
      id,
      name,
      seen,
    )
    if (!result.toArray().length) return false
    // 共有中でも一覧を管理する Durable Object は休止し、メモリ上の通知先は消える。
    this.sql.exec('INSERT OR REPLACE INTO routes(key,room,nonce) VALUES(?,?,?)', key, room, nonce)
    return true
  }

  leave(key: string, room: string, nonce: string) {
    // 遅れて届いた切断で同じ部屋の再接続先を消さない。
    this.sql.exec('DELETE FROM routes WHERE key=? AND room=? AND nonce=?', key, room, nonce)
  }

  active(key: string) {
    return (
      this.sql.exec('SELECT 1 FROM devices WHERE key=? AND revoked=0', key).toArray().length === 1
    )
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
    const rooms = this.sql
      .exec<{ room: string; nonce: string }>(
        'DELETE FROM routes WHERE key=? RETURNING room,nonce',
        target,
      )
      .toArray()
    return { devices: [], rooms, target }
  }
}
