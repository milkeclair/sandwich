import { z } from 'zod'
import { version } from './release'

type Device = { id: string; key: string }
type Stage = 'challenge' | 'waiting' | 'pending' | 'offered' | 'active'
type State = {
  role: 'host' | 'viewer'
  target: string
  stage: Stage
  email: string
  origin: string
  nonce: string
  expires: number
  partner?: string
  session?: string
  device?: Device
}
const proof = z.object({
  type: z.literal('proof'),
  nonce: z.uuid(),
  name: z
    .string()
    .max(32)
    .regex(/^[^\p{Cc}\p{Cf}]*$/u)
    .optional(),
  key: z.string().regex(/^[A-Za-z0-9_-]{43}$/),
  signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
})
const description = z.object({
  type: z.enum(['offer', 'answer']),
  sdp: z.string().min(1).max(50000),
  signature: z.string().regex(/^[A-Za-z0-9_-]{86}$/),
})
function decode(value: string) {
  const text = atob(value.replaceAll('-', '+').replaceAll('_', '/'))
  if (btoa(text).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '') !== value)
    throw Error()
  return Uint8Array.from(text, (c) => c.charCodeAt(0))
}
function state(ws: WebSocket): State {
  return ws.deserializeAttachment()
}
function send(ws: WebSocket, value: object) {
  ws.send(JSON.stringify(value))
}
export class Registration {
  constructor(private ctx: DurableObjectState) {}
  private get(role: string) {
    return this.ctx.getWebSockets(role)[0]
  }
  async connect(request: Request) {
    const url = new URL(request.url)
    const role = url.pathname.startsWith('/v2/host/') ? 'host' : 'viewer'
    const target = url.pathname.split('/').pop()
    const email = request.headers.get('X-Verified-Email')
    if (!target || !email) return new Response(null, { status: 403 })
    const host = this.get('host')
    if (role === 'viewer' && !host) return new Response(null, { status: 404 })
    if (this.get(role) || (role === 'viewer' && host && state(host).stage !== 'waiting'))
      return new Response(null, { status: 409 })
    const pair = new WebSocketPair()
    const ws = pair[1]
    const s: State = {
      role,
      target,
      email,
      stage: 'challenge',
      origin: url.origin + '/',
      nonce: crypto.randomUUID(),
      expires: Date.now() + 30000,
    }
    this.ctx.acceptWebSocket(ws, [role])
    ws.serializeAttachment(s)
    await this.ctx.storage.setAlarm(s.expires)
    send(ws, { type: 'challenge', nonce: s.nonce, version })
    return new Response(null, { status: 101, webSocket: pair[0] })
  }
  private async verify(ws: WebSocket, s: State, raw: unknown) {
    const m = proof.parse(raw)
    const bytes = decode(m.key)
    const key = await crypto.subtle.importKey('raw', bytes, 'Ed25519', false, ['verify'])
    const input = new TextEncoder().encode(
      'sandwich/v2/' + s.origin + s.role + '/' + s.target + '/' + s.nonce,
    )
    if (!(await crypto.subtle.verify('Ed25519', key, decode(m.signature), input))) throw Error()
    const hash = await crypto.subtle.digest('SHA-256', bytes)
    const id = deviceID(hash)
    if (s.expires <= Date.now() || state(ws).stage !== 'challenge' || this.get(s.role) !== ws)
      throw Error()
    s.session = m.nonce
    s.device = { id, key: m.key }
    if (s.role === 'host') {
      if (id !== s.target) throw Error()
      const saved = await this.ctx.storage.get<string>('owner')
      if (saved && saved !== m.key) throw Error()
      if (!saved) await this.ctx.storage.put('owner', m.key)
      s.expires = 0
      s.stage = 'waiting'
      ws.serializeAttachment(s)
      send(ws, { type: 'ready' })
      return
    }
    const host = this.get('host')
    if (!host || id === s.target) throw Error()
    const owner = state(host)
    if (owner.stage !== 'waiting' || !owner.device) throw Error()
    owner.partner = s.nonce
    s.partner = owner.nonce
    owner.stage = s.stage = 'pending'
    owner.expires = s.expires = Date.now() + 60000
    host.serializeAttachment(owner)
    ws.serializeAttachment(s)
    await this.ctx.storage.setAlarm(s.expires)
    send(ws, { type: 'owner', device: owner.device, nonce: owner.session })
    send(host, {
      type: 'request',
      device: s.device,
      email: s.email,
      nonce: s.session,
      name: m.name,
    })
  }
  async message(ws: WebSocket, raw: string | ArrayBuffer) {
    try {
      const s = state(ws)
      if (typeof raw !== 'string' || raw.length > 60000 || (s.expires && s.expires <= Date.now()))
        throw Error()
      const msg = JSON.parse(raw)
      if (s.stage === 'challenge') {
        await this.verify(ws, s, msg)
        return
      }
      const other = this.get(s.role === 'host' ? 'viewer' : 'host')
      if (!other) throw Error()
      const peer = state(other)
      if (
        s.partner !== peer.nonce ||
        peer.partner !== s.nonce ||
        s.stage !== peer.stage ||
        !s.device ||
        !peer.device
      )
        throw Error()
      if (s.role === 'host' && s.stage === 'pending' && msg.type === 'reject')
        return this.end(ws, 'rejected')
      const signal = description.parse(msg)
      if (s.role === 'host' && s.stage === 'pending' && signal.type === 'offer') {
        s.stage = peer.stage = 'offered'
      } else if (s.role === 'viewer' && s.stage === 'offered' && signal.type === 'answer') {
        s.stage = peer.stage = 'active'
        s.expires = peer.expires = 0
      } else throw Error()
      ws.serializeAttachment(s)
      other.serializeAttachment(peer)
      send(other, signal)
    } catch {
      this.end(ws, 'invalid')
    }
  }
  end(ws: WebSocket, reason = 'ended') {
    const s = state(ws)
    const other = this.get(s.role === 'host' ? 'viewer' : 'host')
    if (other && !(s.stage === 'challenge' && s.role === 'viewer')) {
      const peer = state(other)
      if (peer.nonce === s.partner && peer.partner === s.nonce) other.close(1000, reason)
    }
    ws.close(1000, reason)
  }
  alarm() {
    for (const ws of this.ctx.getWebSockets()) {
      const s = state(ws)
      if (s.expires && s.expires <= Date.now()) this.end(ws, 'timeout')
    }
  }
}

function deviceID(hash: ArrayBuffer) {
  const alphabet = 'ABCDEFGHJKMNPQRT'
  const letters = Array.from(new Uint8Array(hash, 0, 6), (b) => alphabet[b >> 4] + alphabet[b & 15])
  return [letters.slice(0, 2), letters.slice(2, 4), letters.slice(4)]
    .map((part) => part.join(''))
    .join('-')
}
