import { DurableObject } from 'cloudflare:workers'
import { z } from 'zod'
import { Registration } from './registration'

interface Env {
  EMAIL: string
  ROOMS: DurableObjectNamespace<Room>
}

export default {
  async fetch(request, env, ctx) {
    const identity = await ctx.access?.getIdentity()
    if (!env.EMAIL || identity?.email !== env.EMAIL) {
      return new Response('Forbidden', { status: 403 })
    }
    const url = new URL(request.url)
    if (url.pathname === '/') {
      return new Response('sandwich', {
        headers: {
          'Content-Type': 'text/plain;charset=utf-8',
          'Cache-Control': 'no-store',
          'Content-Security-Policy':
            "default-src 'none'; connect-src 'self' " +
            url.origin.replace(/^http/, 'ws') +
            "; style-src 'unsafe-inline'; media-src blob:; frame-ancestors 'none'; base-uri 'none'",
          'Permissions-Policy': 'camera=(), microphone=(), display-capture=(self)',
          'Referrer-Policy': 'no-referrer',
        },
      })
    }
    const paired = /^\/v2\/(host|viewer)\/([1-9]\d{8})$/.exec(url.pathname)
    if (
      paired &&
      request.headers.get('Origin') === url.origin &&
      request.headers.get('Upgrade')?.toLowerCase() === 'websocket'
    ) {
      const forwarded = new Request(request)
      forwarded.headers.set('X-Verified-Email', identity.email)
      return env.ROOMS.getByName('v2:' + paired[2]).fetch(forwarded)
    }
    const route = /^\/(host|viewer)\/(\d{9})$/.exec(url.pathname)
    if (
      !route ||
      request.headers.get('Origin') !== url.origin ||
      request.headers.get('Upgrade')?.toLowerCase() !== 'websocket'
    ) {
      return new Response(null, { status: 404 })
    }
    return env.ROOMS.getByName(route[2]).fetch(request)
  },
} satisfies ExportedHandler<Env>

const signal = z.discriminatedUnion('type', [
  z.object({ type: z.literal('offer'), sdp: z.string().max(50000) }),
  z.object({ type: z.literal('answer'), sdp: z.string().max(50000) }),
  z.object({ type: z.literal('reject') }),
])

export class Room extends DurableObject<Env> {
  private registration = new Registration(this.ctx)
  webSocketMessage(ws: WebSocket, raw: string | ArrayBuffer) {
    return this.registration.message(ws, raw)
  }
  webSocketClose(ws: WebSocket) {
    this.registration.end(ws)
  }
  webSocketError(ws: WebSocket) {
    this.registration.end(ws)
  }
  alarm() {
    this.registration.alarm()
  }
  private host?: WebSocket
  private viewer?: WebSocket
  private stage: 'idle' | 'pending' | 'offered' | 'active' = 'idle'
  private deadline?: ReturnType<typeof setTimeout>

  async fetch(request: Request) {
    if (new URL(request.url).pathname.startsWith('/v2/')) return this.registration.connect(request)
    const hosting = new URL(request.url).pathname.startsWith('/host/')
    if (hosting ? this.host : !this.host || this.viewer) {
      return new Response(null, { status: 409 })
    }
    const [client, socket] = Object.values(new WebSocketPair())
    socket.accept()
    socket.addEventListener('close', () => this.end(socket))
    socket.addEventListener('error', () => this.end(socket))
    socket.addEventListener('message', (e) => this.forward(socket, e.data))
    if (hosting) {
      this.host = socket
      socket.send('{"type":"ready"}')
    } else {
      this.viewer = socket
      this.stage = 'pending'
      this.deadline = setTimeout(() => this.end(socket, 'timeout'), 60000)
      this.host?.send('{"type":"request"}')
    }
    return new Response(null, { status: 101, webSocket: client })
  }

  private forward(socket: WebSocket, raw: unknown) {
    if (this.host !== socket && this.viewer !== socket) return
    try {
      if (typeof raw !== 'string' || raw.length > 60000) return this.end(socket)
      const message = signal.parse(JSON.parse(raw))
      if (socket === this.host && this.stage === 'pending') {
        if (message.type === 'reject') return this.end(socket, 'rejected')
        if (message.type === 'offer') {
          this.stage = 'offered'
          this.viewer?.send(JSON.stringify(message))
          return
        }
      }
      if (socket === this.viewer && this.stage === 'offered' && message.type === 'answer') {
        this.stage = 'active'
        clearTimeout(this.deadline ?? null)
        this.host?.send(JSON.stringify(message))
        return
      }
    } catch {
      return this.end(socket)
    }
    this.end(socket)
  }

  private end(socket: WebSocket, reason = 'ended') {
    if (socket !== this.host && socket !== this.viewer) return
    clearTimeout(this.deadline ?? null)
    const peers = [this.host, this.viewer]
    this.host = this.viewer = undefined
    this.stage = 'idle'
    for (const peer of peers) peer?.close(1000, reason)
  }
}
