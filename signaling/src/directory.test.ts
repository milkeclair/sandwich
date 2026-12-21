/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject } from 'cloudflare:test'
import { exports } from 'cloudflare:workers'
import { expect, it } from 'vitest'

const origin = 'https://sandwich.example'
const owner = 'first@example.com'
const other = 'second@example.com'
function encode(bytes: ArrayBuffer) {
  return btoa(String.fromCharCode(...new Uint8Array(bytes)))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replaceAll('=', '')
}
async function device() {
  const pair = await crypto.subtle.generateKey('Ed25519', true, ['sign', 'verify'])
  if (!('publicKey' in pair)) throw Error()
  const raw = await crypto.subtle.exportKey('raw', pair.publicKey)
  if (!(raw instanceof ArrayBuffer)) throw Error()
  const key = encode(raw)
  return {
    entry: { id: 'ABCD-EFGH-JKMN', name: 'PC', key, seen: Date.now() },
    sign: async (target: string, nonce: string) => {
      const bytes = new TextEncoder().encode(`sandwich/devices/${origin}/${target}/${nonce}`)
      return {
        key,
        target,
        nonce,
        signature: encode(await crypto.subtle.sign('Ed25519', pair.privateKey, bytes)),
      }
    },
  }
}
async function setup() {
  const registry = exports.Room.getByName(crypto.randomUUID())
  const admin = await device()
  const lost = await device()
  await registry.register(owner, admin.entry, admin.entry.id, crypto.randomUUID())
  const nonce = crypto.randomUUID()
  await registry.register(owner, lost.entry, lost.entry.id, nonce)
  const proof = async (target: string) =>
    admin.sign(target, await registry.challenge(owner, admin.entry.key))
  return { registry, admin, lost, proof, nonce }
}
it('別の利用者の端末を一覧に含めない', async () => {
  const { registry, proof, admin, lost } = await setup()
  const guest = await device()
  await registry.register(other, guest.entry, guest.entry.id, crypto.randomUUID())
  const res = await registry.manage(owner, origin, await proof('list'))
  expect(res?.devices.map((d) => d.key).sort()).toEqual([admin.entry.key, lost.entry.key].sort())
})
it('他人の鍵を失効できない', async () => {
  const { registry, proof } = await setup()
  const guest = await device()
  await registry.register(other, guest.entry, guest.entry.id, crypto.randomUUID())
  await registry.manage(owner, origin, await proof(guest.entry.key))
  expect(await registry.active(guest.entry.key)).toBe(true)
})
it('署名した相手を入れ替えると失効できない', async () => {
  const { registry, proof, lost } = await setup()
  const request = await proof('list')
  expect(await registry.manage(owner, origin, { ...request, target: lost.entry.key })).toBeNull()
})
it('同じ署名を二度利用できない', async () => {
  const { registry, proof } = await setup()
  const request = await proof('list')
  await registry.manage(owner, origin, request)
  expect(await registry.manage(owner, origin, request)).toBeNull()
})
it('失効した鍵が別のアカウントで復活しない', async () => {
  const { registry, proof, lost } = await setup()
  await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(await registry.register(other, lost.entry, lost.entry.id, crypto.randomUUID())).toBe(false)
})
it('失効した端末では発行済みの要求も使えない', async () => {
  const { registry, proof, lost } = await setup()
  const req = await lost.sign('list', await registry.challenge(owner, lost.entry.key))
  await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(await registry.manage(owner, origin, req)).toBeNull()
})
it('一覧の休止後にも失効した端末の接続先へ通知する', async () => {
  const { registry, proof, lost, nonce } = await setup()
  await evictDurableObject(registry)
  const result = await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(result?.rooms).toEqual([{ room: lost.entry.id, nonce }])
})

it('前の接続の終了が遅れても同じ部屋の新しい通知先を維持する', async () => {
  const { registry, proof, lost } = await setup()
  const room = lost.entry.id
  const previous = crypto.randomUUID()
  await registry.register(owner, lost.entry, room, previous)
  const nonce = crypto.randomUUID()
  await registry.register(owner, lost.entry, room, nonce)
  await registry.leave(lost.entry.key, room, previous)
  const result = await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(result?.rooms).toEqual([{ room, nonce }])
})

it('接続を終了した部屋を失効通知の対象から外す', async () => {
  const { registry, proof, lost, nonce } = await setup()
  const otherNonce = crypto.randomUUID()
  await registry.register(owner, lost.entry, 'other', otherNonce)
  await registry.leave(lost.entry.key, 'other', otherNonce)
  const result = await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(result?.rooms).toEqual([{ room: lost.entry.id, nonce }])
})

it('同じ端末で複数の部屋に接続したときにすべての部屋へ通知する', async () => {
  const { registry, proof, lost } = await setup()
  await registry.register(owner, lost.entry, 'other', crypto.randomUUID())
  const result = await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(result?.rooms.map(({ room }) => room).sort()).toEqual([lost.entry.id, 'other'])
})
