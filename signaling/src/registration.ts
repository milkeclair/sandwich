import { decode } from './directory'
import { deviceID, proof } from './identity'
import type { Room } from './index'
import { advance, type Stage } from './negotiation'
import { version } from './release'

type Device = { id: string; key: string }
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
  lease?: boolean
  viewerRevocation?: boolean
}
function state(ws: WebSocket): State {
  return ws.deserializeAttachment()
}
function send(ws: WebSocket, value: object) {
  ws.send(JSON.stringify(value))
}
export class Registration {
  constructor(
    private ctx: DurableObjectState,
    private registry: () => DurableObjectStub<Room>,
  ) {}
  disconnect(key: string) {
    for (const ws of this.ctx.getWebSockets())
      if (state(ws).device?.key === key) this.end(ws, 'revoked')
  }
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
    send(ws, { type: 'challenge', nonce: s.nonce, version, lease: true })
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
    if (s.role === 'host' ? id !== s.target : id === s.target || !m.commitment) throw Error()
    s.lease = m.lease
    s.viewerRevocation = m.viewerRevocation
    s.device = { id, key: m.key }
    ws.serializeAttachment(s)
    const valid = await this.registry().register(
      s.email,
      { ...s.device, name: m.name ?? '', seen: Date.now() },
      s.target,
      s.nonce,
    )
    if (!valid) return this.end(ws, 'revoked')
    if (s.expires <= Date.now() || ws.readyState !== 1 || state(ws).stage !== 'challenge')
      throw Error()
    s.session = m.nonce
    if (s.role === 'host') {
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
    if (!host) throw Error()
    const owner = state(host)
    if (
      owner.stage !== 'waiting' ||
      !owner.device ||
      !(await this.registry().active(owner.device.key))
    )
      throw Error()
    owner.partner = s.nonce
    s.partner = owner.nonce
    owner.stage = s.stage = 'introduced'
    owner.expires = s.expires = Date.now() + 60000
    host.serializeAttachment(owner)
    ws.serializeAttachment(s)
    await this.ctx.storage.setAlarm(s.expires)
    send(ws, { type: 'owner', device: owner.device, nonce: owner.session })
    send(host, {
      type: 'request',
      commitment: m.commitment,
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
      if (s.stage === 'challenge') return await this.verify(ws, s, msg)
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
      if (
        s.role === 'host' &&
        (s.stage === 'pending' || s.stage === 'comparing') &&
        msg.type === 'reject'
      )
        return this.end(ws, 'rejected')
      const [next, signal] = advance(s.role, s.stage, msg)
      s.stage = peer.stage = next
      if (next === 'active') {
        s.expires = peer.expires = 0
      }
      ws.serializeAttachment(s)
      other.serializeAttachment(peer)
      send(other, signal)
      if (next === 'active') await this.ctx.storage.setAlarm(Date.now() + 30000)
    } catch {
      this.end(ws, 'invalid')
    }
  }
  end(ws: WebSocket, reason = 'ended') {
    const s = state(ws)
    const other = this.get(s.role === 'host' ? 'viewer' : 'host')
    if (other && !(s.stage === 'challenge' && s.role === 'viewer')) {
      const peer = state(other)
      if (peer.nonce === s.partner && peer.partner === s.nonce) {
        const lost = reason === 'revoked' && peer.role === 'host' && peer.viewerRevocation
        other.close(1000, lost ? 'viewer_revoked' : reason)
      }
    }
    ws.close(1000, reason)
  }
  async close(ws: WebSocket) {
    const s = state(ws)
    this.end(ws)
    if (s.device) await this.registry().leave(s.device.key, s.target, s.nonce)
  }
  async alarm() {
    const sockets = this.ctx.getWebSockets()
    for (const ws of sockets) {
      const s = state(ws)
      if (s.expires && s.expires <= Date.now()) this.end(ws, 'timeout')
      if (s.stage === 'active' && sockets.length === 2 && s.device) {
        await this.ctx.storage.setAlarm(Date.now() + 30000)
        if (!(await this.registry().active(s.device.key))) return this.end(ws, 'revoked')
      }
    }
    if (sockets.length !== 2) return
    for (const ws of sockets) {
      const s = state(ws)
      if (s.lease && s.stage === 'active' && ws.readyState === 1) send(ws, { type: 'lease' })
    }
  }
}
