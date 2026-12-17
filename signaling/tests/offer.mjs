import { strict as assert } from 'node:assert'
import { createHash, generateKeyPairSync, sign } from 'node:crypto'
import { once } from 'node:events'
import { readFile } from 'node:fs/promises'
import { test } from 'node:test'
import WebSocket from 'ws'

const origin = 'http://127.0.0.1:' + Number(process.env.PORT)

async function register(t, role, target) {
  const { publicKey, privateKey } = generateKeyPairSync('ed25519')
  const key = publicKey.export({ format: 'jwk' }).x
  const hash = createHash('sha256').update(Buffer.from(key, 'base64url')).digest()
  const id = String(100000000 + (hash.readUInt32BE(0) % 900000000))
  const route = role + '/' + (target ?? id)
  const ws = new WebSocket(origin.replace('http:', 'ws:') + '/v2/' + route, { origin })
  t.after(() => ws.terminate())
  const [challenge] = await once(ws, 'message')
  const input = Buffer.from('sandwich/v2/' + origin + '/' + route + '/' + JSON.parse(challenge).nonce)
  const signature = sign(null, input, privateKey).toString('base64url')
  const registered = once(ws, 'message')
  ws.send(JSON.stringify({ type: 'proof', nonce: crypto.randomUUID(), key, signature }))
  await registered
  return { ws, id }
}

test('承認要求後のオファーを操作側へそのまま届ける', { timeout: 10000 }, async (t) => {
  const offer = JSON.parse(await readFile(new URL('../../protocol/offer.json', import.meta.url), 'utf8'))
  const host = await register(t, 'host')
  const request = once(host.ws, 'message')
  const viewer = await register(t, 'viewer', host.id)
  await request
  const received = once(viewer.ws, 'message')
  host.ws.send(JSON.stringify(offer))
  const [data] = await received
  assert.deepEqual(JSON.parse(data), offer)
})
