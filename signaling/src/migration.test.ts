/// <reference types="@cloudflare/vitest-plugin/types" />
import { runInDurableObject } from 'cloudflare:test'
import { exports } from 'cloudflare:workers'
import { expect, it } from 'vitest'

it('以前の台帳に登録済みの端末でも最初の接続から登録を識別できる', async () => {
  const registry = exports.Room.getByName(crypto.randomUUID())
  await runInDurableObject(registry, (_room, ctx) => {
    ctx.storage.sql.exec(`CREATE TABLE devices (
      key TEXT PRIMARY KEY, owner TEXT NOT NULL, id TEXT NOT NULL,
      name TEXT NOT NULL, seen INTEGER NOT NULL, revoked INTEGER DEFAULT 0,
      nonce TEXT, issued INTEGER)`)
    ctx.storage.sql.exec(
      "INSERT INTO devices(key,owner,id,name,seen) VALUES('existing','owner','device','PC',1)",
    )
  })
  const result = await registry.attach(
    'owner',
    { key: 'existing', id: 'device', seen: 2, name: 'PC' },
    'device',
    crypto.randomUUID(),
  )
  if (typeof result === 'string') throw Error()
  expect(result.generation).toMatch(/^[0-9a-f]{32}$/)
})
