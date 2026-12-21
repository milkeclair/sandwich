/// <reference types="@cloudflare/vitest-plugin/types" />
import { evictDurableObject, runDurableObjectAlarm, runInDurableObject } from 'cloudflare:test'
import { exports } from 'cloudflare:workers'
import { expect, it } from 'vitest'
import { Directory } from './directory'
import { deviceID } from './identity'

function encode(data: ArrayBuffer) {
  return btoa(String.fromCharCode(...new Uint8Array(data)))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replaceAll('=', '')
}

function receive(socket: WebSocket) {
  return new Promise<string>((resolve) => {
    socket.addEventListener('message', (event) => resolve(String(event.data)), { once: true })
  })
}

async function waiting() {
  const pair = await crypto.subtle.generateKey('Ed25519', true, ['sign', 'verify'])
  if (!('publicKey' in pair)) throw Error()
  const raw = await crypto.subtle.exportKey('raw', pair.publicKey)
  if (!(raw instanceof ArrayBuffer)) throw Error()
  const key = encode(raw)
  const id = deviceID(await crypto.subtle.digest('SHA-256', raw))
  const room = exports.Room.getByName('v2:' + id)
  const origin = 'https://sandwich.example'
  const headers = { Origin: origin, Upgrade: 'websocket', 'X-Verified-Email': 'first@example.com' }
  const registry = exports.Room.getByName('devices')
  const email = headers['X-Verified-Email']
  const token = await registry.enrollment(email, key)
  const data = new TextEncoder().encode('sandwich/devices/' + origin + '/enroll/' + token)
  const signed = encode(await crypto.subtle.sign('Ed25519', pair.privateKey, data))
  const registered = await registry.manage(email, origin, {
    key,
    nonce: token,
    target: 'enroll',
    signature: signed,
  })
  if (!registered) throw Error('登録に失敗')
  const response = await room.fetch(origin + '/v2/host/' + id, { headers })
  const ws = response.webSocket
  if (!ws) throw Error('受付を開始できない')
  const challenge = receive(ws)
  ws.accept()
  const { nonce } = JSON.parse(await challenge)
  const input = new TextEncoder().encode(
    'sandwich/registration/v1/' + origin + '/host/' + id + '/' + nonce,
  )
  const signature = encode(await crypto.subtle.sign('Ed25519', pair.privateKey, input))
  const ready = receive(ws)
  ws.send(JSON.stringify({ type: 'proof', nonce: crypto.randomUUID(), key, signature }))
  if (JSON.parse(await ready).type !== 'ready') throw Error('署名を確認できない')
  const proof = async (target: string) => {
    const nonce = await registry.challenge(email, key)
    const data = new TextEncoder().encode(['sandwich/devices', origin, target, nonce].join('/'))
    const signature = encode(await crypto.subtle.sign('Ed25519', pair.privateKey, data))
    return { key, nonce, target, signature }
  }
  return {
    room,
    ws,
    key,
    nonce,
    headers,
    proof,
    registry,
    origin,
    email,
    url: origin + '/v2/viewer/' + id,
  }
}

it('同じ鍵でも古い接続への失効通知は現在の受付を閉じない', async () => {
  const { room, ws, key, headers, url } = await waiting()
  try {
    await room.disconnect(key, crypto.randomUUID())
    const viewer = await room.fetch(url, { headers })
    viewer.webSocket?.accept()
    viewer.webSocket?.close()
    expect(viewer.status).toBe(101)
  } finally {
    ws.close()
  }
})

it('失効時の接続に一致する受付を終了する', async () => {
  const { room, ws, key, nonce } = await waiting()
  const closed = new Promise<string>((resolve) => {
    ws.addEventListener('close', (event) => resolve(event.reason), { once: true })
  })
  await room.disconnect(key, nonce)
  expect(await closed).toBe('revoked')
  ws.close()
})

it('登録削除直後に通知が中断しても台帳の再起動後に古い受付を閉じる', async () => {
  const admin = await waiting()
  const lost = await waiting()
  const { registry, origin, email, proof } = admin
  try {
    const list = await registry.manage(email, origin, await proof('list'))
    const device = list?.devices.find((item) => item.key === lost.key)
    if (!device) throw Error('登録がない')
    const request = await proof(lost.key + '.' + device.generation)
    const closed = new Promise<string>((resolve) => {
      lost.ws.addEventListener('close', (event) => resolve(event.reason), { once: true })
    })
    // 失効の確定後、通知処理へ進む前に呼び出し元が終了する。
    await runInDurableObject(registry, async (_room, ctx) => {
      const result = await new Directory(ctx.storage).manage(email, origin, request)
      if (!result) throw Error('登録を削除できない')
    })
    await evictDurableObject(registry)
    if (!(await runDurableObjectAlarm(registry))) throw Error('通知を再試行できない')
    expect(await closed).toBe('revoked')
  } finally {
    admin.ws.close()
    lost.ws.close()
  }
})

it('通知が届いたら再試行の予約と一時保存した通知先を破棄する', async () => {
  const admin = await waiting()
  const lost = await waiting()
  const { registry, origin, email, proof } = admin
  try {
    const list = await registry.manage(email, origin, await proof('list'))
    const device = list?.devices.find((item) => item.key === lost.key)
    if (!device) throw Error('登録がない')
    const request = await proof(lost.key + '.' + device.generation)
    if (!(await registry.manage(email, origin, request))) throw Error('登録を削除できない')
    await runInDurableObject(registry, async (_room, ctx) => {
      expect(ctx.storage.sql.exec('SELECT * FROM notices').toArray()).toEqual([])
      expect(await ctx.storage.getAlarm()).toBeNull()
    })
  } finally {
    admin.ws.close()
    lost.ws.close()
  }
})
