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
  await registry.register(owner, admin.entry, admin.entry.id)
  await registry.register(owner, lost.entry, lost.entry.id)
  const proof = async (target: string) =>
    admin.sign(target, await registry.challenge(owner, admin.entry.key))
  return { registry, admin, lost, proof }
}
it('別の利用者の端末を一覧に含めない', async () => {
  const { registry, proof, admin, lost } = await setup()
  const guest = await device()
  await registry.register(other, guest.entry, guest.entry.id)
  const res = await registry.manage(owner, origin, await proof('list'))
  expect(res?.devices.map((d) => d.key).sort()).toEqual([admin.entry.key, lost.entry.key].sort())
})
it('他人の鍵を失効できない', async () => {
  const { registry, proof } = await setup()
  const guest = await device()
  await registry.register(other, guest.entry, guest.entry.id)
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
  expect(await registry.register(other, lost.entry, lost.entry.id)).toBe(false)
})
it('失効した端末では発行済みの要求も使えない', async () => {
  const { registry, proof, lost } = await setup()
  const req = await lost.sign('list', await registry.challenge(owner, lost.entry.key))
  await registry.manage(owner, origin, await proof(lost.entry.key))
  expect(await registry.manage(owner, origin, req)).toBeNull()
})
