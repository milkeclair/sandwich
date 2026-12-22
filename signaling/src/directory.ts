import { z } from 'zod'
import { decode, deviceID } from './identity'
import { migrate } from './migration'
import { encoded } from './negotiation'
import { Recovery } from './recovery'

export type Entry = { key: string; id: string; name: string; seen: number }
const action = z
  .object({
    key: encoded,
    target: z.union([
      z.literal('list'),
      z.literal('enroll'),
      z.literal('enroll-host'),
      z.string().regex(/^(host|viewer)\.[a-f0-9]{32}$/),
      z.string().regex(/^[A-Za-z0-9_-]{43}\.[a-f0-9]{32}$/),
    ]),
    nonce: z.uuid(),
    signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
  })
  .strict()

export class Directory {
  private sql: SqlStorage
  readonly recovery: Recovery
  constructor(private storage: DurableObjectStorage) {
    this.sql = storage.sql
    this.recovery = new Recovery(this.sql)
    storage.transactionSync(() => migrate(this.sql))
  }

  attach(owner: string, device: Entry, room: string, nonce: string) {
    const { key, id, name, seen } = device
    const rows = this.sql.exec<{ generation: string }>(
      'UPDATE devices SET seen=?,name=? WHERE key=? AND owner=? AND id=? RETURNING generation',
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

  owner(key: string, generation: string, permission?: string) {
    const [record] = this.sql
      .exec<{ owner: string }>(
        `SELECT owner FROM devices WHERE key=? AND generation=?
         AND (? IS NULL OR (receiver=1 AND permission=?))`,
        key,
        generation,
        permission ?? null,
        permission ?? null,
      )
      .toArray()
    return record?.owner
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
      'UPDATE devices SET nonce=?,issued=? WHERE owner=? AND key=?',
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
    if (target === 'enroll' || target === 'enroll-host') {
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
        "INSERT OR IGNORE INTO devices(key,owner,id,name,seen,generation,receiver,permission) VALUES(?,?,?,'',?,lower(hex(randomblob(16))),?,lower(hex(randomblob(16)))) RETURNING key",
        key,
        owner,
        id,
        now,
        target === 'enroll-host' ? 1 : 0,
      )
      if (!created.toArray().length) return null
      return { devices: [], rooms: [], target }
    }
    const used = this.sql.exec(
      `UPDATE devices SET nonce=NULL WHERE owner=? AND key=? AND nonce=?
       AND issued>? RETURNING key`,
      owner,
      key,
      nonce,
      Date.now() - 30000,
    )
    if (!used.toArray().length) return null
    if (target === 'list') {
      const devices = this.sql
        .exec<Entry & { generation: string; receiver: number }>(
          'SELECT key,id,name,seen,generation,receiver FROM devices WHERE owner=? ORDER BY seen DESC',
          owner,
        )
        .toArray()
        .map(({ receiver, ...entry }) => ({ ...entry, receiver: receiver === 1 }))
      return { devices, rooms: [], target }
    }
    const [subject, generation] = target.split('.')
    if (subject === 'host' || subject === 'viewer') {
      const receiver = subject === 'host' ? 1 : 0
      const changed = this.sql.exec(
        'UPDATE devices SET receiver=?,permission=lower(hex(randomblob(16))) WHERE owner=? AND key=? AND generation=? AND receiver<>? RETURNING key',
        receiver,
        owner,
        key,
        generation,
        receiver,
      )
      if (!changed.toArray().length) return null
      return { devices: [], rooms: [], target }
    }
    if (subject === key) return null
    const result = this.storage.transactionSync(() => this.remove(owner, subject, generation))
    if (result?.rooms.length) await this.storage.setAlarm(Date.now() + 5000)
    return result
  }

  private remove(owner: string, subject: string, generation: string) {
    const removed = this.sql.exec<{ id: string }>(
      'DELETE FROM devices WHERE owner=? AND key=? AND generation=? RETURNING id',
      owner,
      subject,
      generation,
    )
    const [deleted] = removed.toArray()
    if (!deleted) return null
    this.sql.exec('DELETE FROM enrollments WHERE key=?', subject)
    this.sql.exec(
      'INSERT INTO notices(key,room,nonce) SELECT key,room,nonce FROM routes WHERE key=?',
      subject,
    )
    const rooms = this.sql
      .exec<{ room: string; nonce: string }>(
        'DELETE FROM routes WHERE key=? RETURNING room,nonce',
        subject,
      )
      .toArray()
    return { devices: [], rooms, target: subject }
  }
}
